package store

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"GoPurgeDisk/internal/config"
	"GoPurgeDisk/internal/model"
	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

// Open 初始化 SQLite 数据库（位于 %APPDATA%\GoPurgeDisk\data.db）
func Open() (*Store, error) {
	dir, err := config.GetAppDataDir()
	if err != nil {
		return nil, err
	}
	return OpenPath(filepath.Join(dir, "data.db"))
}

// OpenPath 打开指定路径的 SQLite 数据库（便于测试）
func OpenPath(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("打开 SQLite 失败: %w", err)
	}
	db.SetMaxOpenConns(1)

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	_ = s.pruneOldLogs(30)
	return s, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) migrate() error {
	stmts := []string{
		`PRAGMA foreign_keys = ON;`,
		`PRAGMA journal_mode = WAL;`,
		`CREATE TABLE IF NOT EXISTS clean_history (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			task_type     TEXT NOT NULL,
			delete_mode   TEXT NOT NULL,
			file_count    INTEGER NOT NULL,
			freed_bytes   INTEGER NOT NULL,
			skipped_count INTEGER DEFAULT 0,
			created_at    DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS clean_logs (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			history_id  INTEGER NOT NULL,
			file_path   TEXT NOT NULL,
			file_size   INTEGER NOT NULL,
			status      TEXT NOT NULL,
			error_msg   TEXT,
			FOREIGN KEY (history_id) REFERENCES clean_history(id) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS user_whitelist (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			path        TEXT NOT NULL UNIQUE,
			note        TEXT,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE TABLE IF NOT EXISTS app_settings (
			key         TEXT PRIMARY KEY,
			value       TEXT NOT NULL,
			updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,
		`CREATE INDEX IF NOT EXISTS idx_clean_logs_history_id ON clean_logs(history_id);`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("初始化数据库表失败: %w", err)
		}
	}
	return nil
}

func (s *Store) pruneOldLogs(days int) error {
	cutoff := time.Now().AddDate(0, 0, -days).Format("2006-01-02 15:04:05")
	_, err := s.db.Exec(
		`DELETE FROM clean_logs WHERE history_id IN (SELECT id FROM clean_history WHERE created_at < ?)`,
		cutoff,
	)
	return err
}

// RecordClean 将一次清理汇总及其明细日志写入事务
func (s *Store) RecordClean(taskType, deleteMode string, fileCount, skippedCount int, freedBytes uint64, logs []model.CleanLog) (int64, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(
		`INSERT INTO clean_history (task_type, delete_mode, file_count, freed_bytes, skipped_count, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		taskType, deleteMode, fileCount, int64(freedBytes), skippedCount, time.Now().Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		return 0, err
	}
	historyID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	if len(logs) > 0 {
		stmt, err := tx.Prepare(`INSERT INTO clean_logs (history_id, file_path, file_size, status, error_msg) VALUES (?, ?, ?, ?, ?)`)
		if err != nil {
			return 0, err
		}
		defer stmt.Close()

		for _, l := range logs {
			if _, err := stmt.Exec(historyID, l.FilePath, int64(l.FileSize), l.Status, l.ErrorMsg); err != nil {
				return 0, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return historyID, nil
}

// GetCleanHistory 获取清理历史记录
func (s *Store) GetCleanHistory(limit int) ([]model.CleanHistory, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query(
		`SELECT id, task_type, delete_mode, file_count, freed_bytes, skipped_count, created_at
		 FROM clean_history ORDER BY id DESC LIMIT ?`, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.CleanHistory
	for rows.Next() {
		var h model.CleanHistory
		var freed int64
		if err := rows.Scan(&h.ID, &h.TaskType, &h.DeleteMode, &h.FileCount, &freed, &h.SkippedCount, &h.CreatedAt); err != nil {
			return nil, err
		}
		if freed > 0 {
			h.FreedBytes = uint64(freed)
		}
		list = append(list, h)
	}
	return list, rows.Err()
}

// GetCleanLogs 获取指定历史记录的明细日志
func (s *Store) GetCleanLogs(historyID int64, limit int) ([]model.CleanLog, error) {
	if limit <= 0 {
		limit = 500
	}
	rows, err := s.db.Query(
		`SELECT id, history_id, file_path, file_size, status, COALESCE(error_msg, '')
		 FROM clean_logs WHERE history_id = ? ORDER BY id ASC LIMIT ?`, historyID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.CleanLog
	for rows.Next() {
		var l model.CleanLog
		var sz int64
		if err := rows.Scan(&l.ID, &l.HistoryID, &l.FilePath, &sz, &l.Status, &l.ErrorMsg); err != nil {
			return nil, err
		}
		if sz > 0 {
			l.FileSize = uint64(sz)
		}
		list = append(list, l)
	}
	return list, rows.Err()
}

// GetDashboardStats 获取仪表盘累计清理统计
func (s *Store) GetDashboardStats() (uint64, int, string, error) {
	var totalFreed sql.NullInt64
	var totalCount int
	var lastClean sql.NullString

	err := s.db.QueryRow(
		`SELECT COALESCE(SUM(freed_bytes), 0), COUNT(*), MAX(created_at) FROM clean_history`,
	).Scan(&totalFreed, &totalCount, &lastClean)
	if err != nil {
		return 0, 0, "", err
	}
	var freed uint64
	if totalFreed.Valid && totalFreed.Int64 > 0 {
		freed = uint64(totalFreed.Int64)
	}
	return freed, totalCount, lastClean.String, nil
}

// ListWhitelist 获取所有用户自定义白名单
func (s *Store) ListWhitelist() ([]model.WhitelistItem, error) {
	rows, err := s.db.Query(`SELECT id, path, COALESCE(note, ''), created_at FROM user_whitelist ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.WhitelistItem
	for rows.Next() {
		var item model.WhitelistItem
		if err := rows.Scan(&item.ID, &item.Path, &item.Note, &item.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

// AddWhitelist 添加用户白名单路径
func (s *Store) AddWhitelist(path, note string) (model.WhitelistItem, error) {
	cleaned := filepath.Clean(strings.TrimSpace(path))
	if cleaned == "" || cleaned == "." {
		return model.WhitelistItem{}, fmt.Errorf("白名单路径不能为空")
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := s.db.Exec(
		`INSERT INTO user_whitelist (path, note, created_at) VALUES (?, ?, ?)`,
		cleaned, strings.TrimSpace(note), now,
	)
	if err != nil {
		return model.WhitelistItem{}, fmt.Errorf("添加白名单失败（路径可能已存在）: %w", err)
	}
	id, _ := res.LastInsertId()
	return model.WhitelistItem{
		ID:        id,
		Path:      cleaned,
		Note:      strings.TrimSpace(note),
		CreatedAt: now,
	}, nil
}

// RemoveWhitelist 删除指定 ID 的白名单记录
func (s *Store) RemoveWhitelist(id int64) error {
	_, err := s.db.Exec(`DELETE FROM user_whitelist WHERE id = ?`, id)
	return err
}

// GetSetting 读取持久化应用配置
func (s *Store) GetSetting(key string) (string, error) {
	var val string
	err := s.db.QueryRow(`SELECT value FROM app_settings WHERE key = ?`, key).Scan(&val)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return val, err
}

// SetSetting 保存持久化应用配置（存在则更新）
func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(
		`INSERT INTO app_settings (key, value, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, time.Now().Format("2006-01-02 15:04:05"),
	)
	return err
}
