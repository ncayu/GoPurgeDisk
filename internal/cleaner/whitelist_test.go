package cleaner

import "testing"

func TestIsProtectedPath(t *testing.T) {
	userWL := []string{`D:\ImportantProjects`}

	blockedCases := []string{
		`C:\`,
		`C:\Windows`,
		`C:\Windows\System32`,
		`C:\Windows\System32\kernel32.dll`,
		`C:\Windows\SysWOW64\ntdll.dll`,
		`C:\Windows\WinSxS\amd64_test`,
		`C:\Windows\Boot\BCD`,
		`C:\pagefile.sys`,
		`C:\hiberfil.sys`,
		`C:\bootmgr`,
		`C:\Program Files`,
		`D:\ImportantProjects`,
		`D:\ImportantProjects\secret.db`,
	}

	for _, p := range blockedCases {
		ok, reason := IsProtectedPath(p, userWL)
		if !ok {
			t.Errorf("expected path %q to be protected, but it was NOT blocked", p)
		} else if reason == "" {
			t.Errorf("expected non-empty reason for protected path %q", p)
		}
	}

	allowedCases := []string{
		`C:\Windows\Temp\abc.tmp`,
		`C:\Users\Demo\AppData\Local\Temp\cache.dat`,
		`D:\Downloads\installer.exe`,
	}

	for _, p := range allowedCases {
		ok, reason := IsProtectedPath(p, userWL)
		if ok {
			t.Errorf("expected path %q to be allowed, but blocked with: %s", p, reason)
		}
	}
}
