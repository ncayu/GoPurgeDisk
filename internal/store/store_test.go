package store

import (
	"path/filepath"
	"testing"

	"GoPurgeDisk/internal/model"
)

func TestStoreHistoryAndWhitelist(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	s, err := OpenPath(dbPath)
	if err != nil {
		t.Fatalf("OpenPath failed: %v", err)
	}
	defer s.Close()

	// 写入清理历史与日志
	id, err := s.RecordClean("junk", "recycle_bin", 2, 1, 4096, []model.CleanLog{
		{FilePath: `C:\Temp\a.tmp`, FileSize: 2048, Status: "deleted"},
		{FilePath: `C:\Temp\b.tmp`, FileSize: 2048, Status: "deleted"},
		{FilePath: `C:\Temp\lock.tmp`, FileSize: 512, Status: "skipped", ErrorMsg: "被占用"},
	})
	if err != nil || id <= 0 {
		t.Fatalf("RecordClean failed: id=%d err=%v", id, err)
	}

	freed, cnt, lastAt, err := s.GetDashboardStats()
	if err != nil || freed != 4096 || cnt != 1 || lastAt == "" {
		t.Fatalf("unexpected stats: freed=%d cnt=%d lastAt=%q err=%v", freed, cnt, lastAt, err)
	}

	logs, err := s.GetCleanLogs(id, 100)
	if err != nil || len(logs) != 3 {
		t.Fatalf("expected 3 logs, got %d err=%v", len(logs), err)
	}

	// 测试白名单增删查
	item, err := s.AddWhitelist(`D:\WorkData`, "重要工作目录")
	if err != nil {
		t.Fatalf("AddWhitelist failed: %v", err)
	}
	list, err := s.ListWhitelist()
	if err != nil || len(list) != 1 || list[0].Path != `D:\WorkData` {
		t.Fatalf("unexpected whitelist: %+v err=%v", list, err)
	}
	if err := s.RemoveWhitelist(item.ID); err != nil {
		t.Fatalf("RemoveWhitelist failed: %v", err)
	}

	// 测试应用配置持久化（如主题偏好）
	if err := s.SetSetting("theme_id", "nord"); err != nil {
		t.Fatalf("SetSetting failed: %v", err)
	}
	if val, err := s.GetSetting("theme_id"); err != nil || val != "nord" {
		t.Fatalf("expected theme_id=nord, got %q err=%v", val, err)
	}
	if err := s.SetSetting("theme_id", "mint"); err != nil {
		t.Fatalf("SetSetting update failed: %v", err)
	}
	if val, err := s.GetSetting("theme_id"); err != nil || val != "mint" {
		t.Fatalf("expected updated theme_id=mint, got %q err=%v", val, err)
	}
}
