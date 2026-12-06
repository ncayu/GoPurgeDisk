package cleaner

import (
	"os"
	"path/filepath"
	"strings"
)

// 硬编码系统关键保护目录（任何规则或用户操作均不可删除）
var protectedDirs = []string{
	`C:\Windows\System32`,
	`C:\Windows\SysWOW64`,
	`C:\Windows\WinSxS`,
	`C:\Windows\Boot`,
	`C:\Windows\servicing`,
	`C:\Windows\SystemApps`,
	`C:\Program Files`,
	`C:\Program Files (x86)`,
	`C:\ProgramData\Microsoft\Windows Defender`,
	`C:\Recovery`,
	`C:\System Volume Information`,
}

// 禁止直接删除的系统根目录关键文件
var protectedRootFiles = map[string]bool{
	"bootmgr":      true,
	"bootnxt":      true,
	"ntldr":        true,
	"pagefile.sys": true,
	"hiberfil.sys": true,
	"swapfile.sys": true,
	"bootsect.bak": true,
	"bcd":          true,
}

func normalizePath(p string) string {
	cleaned := filepath.Clean(strings.TrimSpace(p))
	return strings.ToLower(cleaned)
}

func isSameOrUnder(target, base string) bool {
	if target == base {
		return true
	}
	if !strings.HasSuffix(base, `\`) {
		base += `\`
	}
	return strings.HasPrefix(target, base)
}

// IsProtectedPath 检查目标路径是否命中硬编码系统保护白名单或用户自定义白名单
func IsProtectedPath(targetPath string, userWhitelist []string) (bool, string) {
	if strings.TrimSpace(targetPath) == "" {
		return true, "空路径受保护"
	}

	abs, err := filepath.Abs(targetPath)
	if err != nil {
		abs = targetPath
	}
	norm := normalizePath(abs)

	// 1. 禁止删除驱动器根目录（如 C:\）或 Windows 根目录本身
	if len(norm) <= 3 && strings.HasSuffix(norm, `:\`) {
		return true, "禁止删除驱动器根目录"
	}
	winDir := os.Getenv("SystemRoot")
	if winDir == "" {
		winDir = `C:\Windows`
	}
	if norm == normalizePath(winDir) {
		return true, "禁止删除 Windows 系统根目录"
	}

	// 2. 检查系统根目录引导与页面文件
	dir := filepath.Dir(norm)
	base := strings.ToLower(filepath.Base(norm))
	if len(dir) <= 3 && strings.HasSuffix(dir, `:\`) && protectedRootFiles[base] {
		return true, "受保护的系统引导/虚拟内存文件"
	}

	// 3. 检查硬编码关键系统目录（包含其子路径，同时禁止删除它们的父路径）
	for _, pDir := range protectedDirs {
		normProtected := normalizePath(pDir)
		if isSameOrUnder(norm, normProtected) || isSameOrUnder(normProtected, norm) {
			return true, "命中硬编码系统核心保护白名单: " + pDir
		}
	}

	// 4. 检查用户自定义白名单
	for _, uPath := range userWhitelist {
		if strings.TrimSpace(uPath) == "" {
			continue
		}
		normUser := normalizePath(uPath)
		if isSameOrUnder(norm, normUser) || isSameOrUnder(normUser, norm) {
			return true, "命中用户自定义白名单: " + uPath
		}
	}

	return false, ""
}

// GetHardcodedWhitelist 返回内置硬编码保护路径列表（供前端设置页只读展示）
func GetHardcodedWhitelist() []string {
	out := make([]string, len(protectedDirs))
	copy(out, protectedDirs)
	return out
}
