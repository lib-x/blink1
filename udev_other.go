//go:build !linux

package blink1

import "fmt"

// UdevRulesInstalled always returns false on non-Linux platforms.
func UdevRulesInstalled() bool {
	return false
}

// InstallUdevRules is only available on Linux.
func InstallUdevRules() error {
	return fmt.Errorf("blink1: udev rules are only used on Linux")
}

// EnsureUdevRules is only available on Linux.
func EnsureUdevRules() error {
	return InstallUdevRules()
}

// ShellInstallUdevRulesCommand returns an empty string on non-Linux platforms.
func ShellInstallUdevRulesCommand() string {
	return ""
}
