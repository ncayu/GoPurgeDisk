package cleaner

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"GoPurgeDisk/internal/model"
	"GoPurgeDisk/internal/store"
	"GoPurgeDisk/internal/winapi"
)

type ProgressFunc func(p model.CleanProgress)

type Cleaner struct {
	store *store.Store
}

func New(s *store.Store) *Cleaner {
	return &Cleaner{store: s}
}

// Execute 执行安全清理任务（带白名单拦截、占用跳过、SQLite 审计日志）
func (c *Cleaner) Execute(ctx context.Context, taskID string, req model.CleanRequest, onProgress ProgressFunc) (model.CleanResult, error) {
	var result model.CleanResult
	var logs []model.CleanLog

	// 读取用户自定义白名单
	var userWhitelist []string
	if c.store != nil {
		if items, err := c.store.ListWhitelist(); err == nil {
			for _, it := range items {
				userWhitelist = append(userWhitelist, it.Path)
			}
		}
	}

	totalCount := len(req.Paths)
	if req.EmptyRecycleBin {
		totalCount++
	}
	processed := 0
	isAdmin := winapi.IsAdmin()

	// 1. 如勾选了清空回收站，调用 Win32 SHEmptyRecycleBinW
	if req.EmptyRecycleBin {
		select {
		case <-ctx.Done():
			return result, ctx.Err()
		default:
		}

		_, rbBytes, _ := winapi.QueryRecycleBin()
		if err := winapi.EmptyRecycleBin(); err != nil {
			result.FailedCount++
			result.Errors = append(result.Errors, fmt.Sprintf("回收站清空失败: %v", err))
			logs = append(logs, model.CleanLog{
				FilePath: "$Recycle.Bin",
				FileSize: rbBytes,
				Status:   "failed",
				ErrorMsg: err.Error(),
			})
		} else {
			result.SuccessCount++
			result.FreedBytes += rbBytes
			logs = append(logs, model.CleanLog{
				FilePath: "$Recycle.Bin",
				FileSize: rbBytes,
				Status:   "deleted",
			})
		}
		processed++
		if onProgress != nil {
			onProgress(model.CleanProgress{
				TaskID:         taskID,
				CurrentPath:    "Windows 回收站",
				ProcessedCount: processed,
				TotalCount:     totalCount,
				FreedBytes:     result.FreedBytes,
				SkippedCount:   result.SkippedCount,
			})
		}
	}

	// 2. 逐条清理目标文件/目录
	for _, p := range req.Paths {
		select {
		case <-ctx.Done():
			result.Errors = append(result.Errors, "清理任务已被用户取消")
			goto finish
		default:
		}

		processed++

		// 最底层硬编码 + 用户白名单拦截
		if protected, reason := IsProtectedPath(p, userWhitelist); protected {
			result.SkippedCount++
			result.Errors = append(result.Errors, fmt.Sprintf("已拦截 [%s]: %s", p, reason))
			logs = append(logs, model.CleanLog{
				FilePath: p,
				FileSize: 0,
				Status:   "skipped",
				ErrorMsg: reason,
			})
			c.emitProgress(onProgress, taskID, p, processed, totalCount, result)
			continue
		}

		// 检查重解析点，避免跟随符号链接删除外部目标
		if winapi.IsReparsePoint(p) {
			result.SkippedCount++
			logs = append(logs, model.CleanLog{
				FilePath: p,
				FileSize: 0,
				Status:   "skipped",
				ErrorMsg: "跳过符号链接/重解析点",
			})
			c.emitProgress(onProgress, taskID, p, processed, totalCount, result)
			continue
		}

		info, statErr := os.Lstat(p)
		if statErr != nil {
			if os.IsNotExist(statErr) {
				result.SkippedCount++
				continue
			}
			result.SkippedCount++
			logs = append(logs, model.CleanLog{
				FilePath: p,
				Status:   "skipped",
				ErrorMsg: statErr.Error(),
			})
			c.emitProgress(onProgress, taskID, p, processed, totalCount, result)
			continue
		}

		var itemSize uint64
		if !info.IsDir() {
			itemSize = uint64(info.Size())
		}

		var delErr error
		if req.ToRecycleBin {
			delErr = winapi.MoveToRecycleBin(p)
		} else {
			delErr = os.RemoveAll(p)
		}

		if delErr != nil {
			if winapi.IsSharingViolation(delErr) {
				if req.DelayRebootOnLocked && isAdmin && !info.IsDir() {
					if schedErr := winapi.ScheduleDeleteOnReboot(p); schedErr == nil {
						result.SkippedCount++
						logs = append(logs, model.CleanLog{
							FilePath: p,
							FileSize: itemSize,
							Status:   "reboot_scheduled",
							ErrorMsg: "文件被占用，已标记下次重启时删除",
						})
						c.emitProgress(onProgress, taskID, p, processed, totalCount, result)
						continue
					}
				}
				result.SkippedCount++
				logs = append(logs, model.CleanLog{
					FilePath: p,
					FileSize: itemSize,
					Status:   "skipped",
					ErrorMsg: "文件正在被其他进程占用",
				})
			} else if os.IsPermission(delErr) {
				result.SkippedCount++
				logs = append(logs, model.CleanLog{
					FilePath: p,
					FileSize: itemSize,
					Status:   "skipped",
					ErrorMsg: "权限不足，请以管理员身份运行",
				})
			} else {
				result.FailedCount++
				if len(result.Errors) < 50 {
					result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", p, delErr))
				}
				logs = append(logs, model.CleanLog{
					FilePath: p,
					FileSize: itemSize,
					Status:   "failed",
					ErrorMsg: delErr.Error(),
				})
			}
		} else {
			result.SuccessCount++
			result.FreedBytes += itemSize
			logs = append(logs, model.CleanLog{
				FilePath: p,
				FileSize: itemSize,
				Status:   "deleted",
			})
		}

		c.emitProgress(onProgress, taskID, p, processed, totalCount, result)
	}

finish:
	if c.store != nil && (result.SuccessCount > 0 || result.SkippedCount > 0 || result.FailedCount > 0) {
		deleteMode := "permanent"
		if req.ToRecycleBin {
			deleteMode = "recycle_bin"
		}
		taskType := req.TaskType
		if taskType == "" {
			taskType = "junk"
		}
		if id, err := c.store.RecordClean(taskType, deleteMode, result.SuccessCount, result.SkippedCount, result.FreedBytes, logs); err == nil {
			result.HistoryID = id
		}
	}

	return result, nil
}

func (c *Cleaner) emitProgress(onProgress ProgressFunc, taskID, currentPath string, processed, total int, result model.CleanResult) {
	if onProgress == nil {
		return
	}
	onProgress(model.CleanProgress{
		TaskID:         taskID,
		CurrentPath:    currentPath,
		ProcessedCount: processed,
		TotalCount:     total,
		FreedBytes:     result.FreedBytes,
		SkippedCount:   result.SkippedCount,
	})
}

// RunWinSxSCleanup 调用系统原生 DISM 命令安全清理 WinSxS 组件存储
func (c *Cleaner) RunWinSxSCleanup(ctx context.Context) (string, error) {
	if !winapi.IsAdmin() {
		return "", fmt.Errorf("WinSxS 组件清理需要管理员权限，请先提权重启")
	}
	cmd := exec.CommandContext(ctx, "Dism.exe", "/online", "/Cleanup-Image", "/StartComponentCleanup")
	out, err := cmd.CombinedOutput()
	output := strings.TrimSpace(string(out))
	if err != nil {
		return output, fmt.Errorf("DISM 执行失败: %w", err)
	}
	return output, nil
}
