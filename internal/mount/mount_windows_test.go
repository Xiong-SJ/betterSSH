//go:build windows

package mount

import "testing"

func TestWindowsMountPointSafety(t *testing.T) {
	t.Setenv("USERPROFILE", `C:\Users\Alice`)
	for _, path := range []string{`C:\`, `D:\`, `D:\mnt\..`, `\\server\share`, `c:\USERS`, `C:\users\alice`, `~\..`} {
		if _, err := ValidateMountPoint(path); err == nil {
			t.Errorf("unsafe mount point %q accepted", path)
		}
	}
	for _, path := range []string{`C:\Users\Alice2`, `D:\mnt`} {
		if got, err := ValidateMountPoint(path); err != nil || got != path {
			t.Errorf("ValidateMountPoint(%q) = %q, %v", path, got, err)
		}
	}
}
