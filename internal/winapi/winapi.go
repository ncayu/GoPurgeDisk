//go:build windows

package winapi

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"GoPurgeDisk/internal/model"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

var (
	modShell32             = windows.NewLazySystemDLL("shell32.dll")
	procSHEmptyRecycleBinW = modShell32.NewProc("SHEmptyRecycleBinW")
	procSHQueryRecycleBinW = modShell32.NewProc("SHQueryRecycleBinW")
	procSHFileOperationW   = modShell32.NewProc("SHFileOperationW")
)

const (
	sherbNoConfirmation = 0x00000001
	sherbNoProgressUI   = 0x00000002
	sherbNoSound        = 0x00000004

	foDelete = 0x0003

	fofSilent         = 0x0004
	fofNoConfirmation = 0x0010
	fofAllowUndo      = 0x0040
	fofNoErrorUI      = 0x0400
)

type shFileOpStructW struct {
	Hwnd                 uintptr
	Func                 uint32
	From                 *uint16
	To                   *uint16
	Flags                uint16
	AnyOperationsAborted int32
	NameMappings         uintptr
	ProgressTitle        *uint16
}

type shQueryRBInfo struct {
	Size     uint32
	Bytes    int64
	NumItems int64
}

// GetDiskList 获取本机所有逻辑分区的容量与文件系统信息
func GetDiskList() ([]model.DiskInfo, error) {
	mask, err := windows.GetLogicalDrives()
	if err != nil {
		return nil, fmt.Errorf("GetLogicalDrives failed: %w", err)
	}

	var disks []model.DiskInfo
	for i := 0; i < 26; i++ {
		if (mask & (1 << uint(i))) == 0 {
			continue
		}
		driveLetter := fmt.Sprintf("%c:", 'A'+i)
		rootPath := driveLetter + `\`
		rootPtr, err := windows.UTF16PtrFromString(rootPath)
		if err != nil {
			continue
		}

		driveType := windows.GetDriveType(rootPtr)
		typeStr := ""
		switch driveType {
		case windows.DRIVE_FIXED:
			typeStr = "Fixed"
		case windows.DRIVE_REMOVABLE:
			typeStr = "Removable"
		case windows.DRIVE_REMOTE:
			typeStr = "Network"
		default:
			// 跳过光驱、RAM 盘与无效驱动器
			continue
		}

		var freeBytesAvailable, totalBytes, totalFreeBytes uint64
		if err := windows.GetDiskFreeSpaceEx(rootPtr, &freeBytesAvailable, &totalBytes, &totalFreeBytes); err != nil {
			continue
		}
		if totalBytes == 0 {
			continue
		}

		var volNameBuf [256]uint16
		var fsNameBuf [256]uint16
		var serial, maxCompLen, fsFlags uint32
		_ = windows.GetVolumeInformation(
			rootPtr,
			&volNameBuf[0],
			uint32(len(volNameBuf)),
			&serial,
			&maxCompLen,
			&fsFlags,
			&fsNameBuf[0],
			uint32(len(fsNameBuf)),
		)

		usedBytes := totalBytes - totalFreeBytes
		usedPercent := float64(usedBytes) / float64(totalBytes) * 100.0

		disks = append(disks, model.DiskInfo{
			Drive:       driveLetter,
			Label:       windows.UTF16ToString(volNameBuf[:]),
			FileSystem:  windows.UTF16ToString(fsNameBuf[:]),
			DriveType:   typeStr,
			TotalBytes:  totalBytes,
			FreeBytes:   totalFreeBytes,
			UsedBytes:   usedBytes,
			UsedPercent: usedPercent,
		})
	}
	return disks, nil
}

// IsReparsePoint 检测路径是否为 NTFS 重解析点（Junction / Symlink）
func IsReparsePoint(path string) bool {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	attrs, err := windows.GetFileAttributes(p)
	if err != nil {
		return false
	}
	return (attrs & windows.FILE_ATTRIBUTE_REPARSE_POINT) != 0
}

// IsAdmin 检测当前进程是否具有管理员权限
func IsAdmin() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

// RestartAsAdmin 通过 ShellExecuteW runas 触发 UAC 提权重启自身
func RestartAsAdmin() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cwd, _ := os.Getwd()

	verbPtr, _ := windows.UTF16PtrFromString("runas")
	exePtr, _ := windows.UTF16PtrFromString(exe)
	cwdPtr, _ := windows.UTF16PtrFromString(cwd)
	argPtr, _ := windows.UTF16PtrFromString(strings.Join(os.Args[1:], " "))

	if err := windows.ShellExecute(0, verbPtr, exePtr, argPtr, cwdPtr, windows.SW_SHOWNORMAL); err != nil {
		return fmt.Errorf("UAC 提权失败或被用户取消: %w", err)
	}
	return nil
}

// QueryRecycleBin 查询回收站中的项目总数和总字节数
func QueryRecycleBin() (int64, uint64, error) {
	var info shQueryRBInfo
	info.Size = uint32(unsafe.Sizeof(info))
	ret, _, _ := procSHQueryRecycleBinW.Call(0, uintptr(unsafe.Pointer(&info)))
	if ret != 0 {
		return 0, 0, fmt.Errorf("SHQueryRecycleBinW failed: 0x%x", ret)
	}
	if info.Bytes < 0 {
		info.Bytes = 0
	}
	return info.NumItems, uint64(info.Bytes), nil
}

// EmptyRecycleBin 调用 Win32 SHEmptyRecycleBinW 清空回收站
func EmptyRecycleBin() error {
	flags := uintptr(sherbNoConfirmation | sherbNoProgressUI | sherbNoSound)
	ret, _, _ := procSHEmptyRecycleBinW.Call(0, 0, flags)
	// S_OK (0) 或 E_UNEXPECTED (0x8000FFFF，表示回收站本就为空) 均视为成功
	if ret == 0 || uint32(ret) == 0x8000FFFF {
		return nil
	}
	return fmt.Errorf("清空回收站失败 (HRESULT=0x%x)", ret)
}

// MoveToRecycleBin 使用 SHFileOperationW 将文件或目录移至回收站
func MoveToRecycleBin(path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	// SHFileOperationW 要求 pFrom 以双空字符 (\0\0) 结尾
	utf16Path, err := windows.UTF16FromString(absPath)
	if err != nil {
		return err
	}
	utf16Path = append(utf16Path, 0)

	op := shFileOpStructW{
		Hwnd:  0,
		Func:  foDelete,
		From:  &utf16Path[0],
		To:    nil,
		Flags: fofAllowUndo | fofNoConfirmation | fofNoErrorUI | fofSilent,
	}

	ret, _, _ := procSHFileOperationW.Call(uintptr(unsafe.Pointer(&op)))
	if ret != 0 {
		if ret == 32 || ret == 33 {
			return windows.ERROR_SHARING_VIOLATION
		}
		return fmt.Errorf("SHFileOperationW 移至回收站失败 (code=%d)", ret)
	}
	if op.AnyOperationsAborted != 0 {
		return errors.New("操作被中止")
	}
	return nil
}

// ScheduleDeleteOnReboot 标记文件在下次 Windows 重启时删除（需管理员权限）
func ScheduleDeleteOnReboot(path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	p, err := windows.UTF16PtrFromString(absPath)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(p, nil, windows.MOVEFILE_DELAY_UNTIL_REBOOT)
}

// OpenInExplorer 在资源管理器中打开并选中目标文件或目录
func OpenInExplorer(path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	cmd := exec.Command("explorer.exe", fmt.Sprintf("/select,%s", absPath))
	return cmd.Start()
}

// OpenFile 使用系统默认关联程序打开文件或目录
func OpenFile(path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	verbPtr, _ := windows.UTF16PtrFromString("open")
	filePtr, err := windows.UTF16PtrFromString(absPath)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verbPtr, filePtr, nil, nil, windows.SW_SHOWNORMAL)
}

// IsServiceRunning 检测指定 Windows 服务是否处于运行中
func IsServiceRunning(serviceName string) (bool, error) {
	m, err := mgr.Connect()
	if err != nil {
		return false, err
	}
	defer m.Disconnect()

	s, err := m.OpenService(serviceName)
	if err != nil {
		return false, err
	}
	defer s.Close()

	status, err := s.Query()
	if err != nil {
		return false, err
	}
	return status.State == svc.Running, nil
}

// IsSharingViolation 判断错误是否为文件被占用/锁定
func IsSharingViolation(err error) bool {
	if err == nil {
		return false
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return errno == windows.ERROR_SHARING_VIOLATION || errno == windows.ERROR_LOCK_VIOLATION
	}
	return errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_LOCK_VIOLATION)
}
