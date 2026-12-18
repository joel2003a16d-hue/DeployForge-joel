package platform

import (
	"fmt"
	"runtime"
)

// ValidateTarget checks whether the current system matches the required OS/Arch
func ValidateTarget(allowedOS, allowedArch []string) error {
	currentOS := runtime.GOOS
	currentArch := runtime.GOARCH

	if len(allowedOS) > 0 && !contains(allowedOS, currentOS) {
		return fmt.Errorf("unsupported OS: %s (allowed: %v)", currentOS, allowedOS)
	}

	if len(allowedArch) > 0 && !contains(allowedArch, currentArch) {
		return fmt.Errorf("unsupported architecture: %s (allowed: %v)", currentArch, allowedArch)
	}

	return nil
}

func contains(list []string, item string) bool {
	for _, v := range list {
		if v == item {
			return true
		}
	}
	return false
}

// Detect returns a short description of the current environment
func Detect() string {
	return fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH)
}
