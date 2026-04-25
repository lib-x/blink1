//go:build linux

package blink1

import (
	"fmt"
	"os"
	"os/exec"
)

// UdevRulesInstalled reports whether the standard blink(1) udev rules file exists.
func UdevRulesInstalled() bool {
	_, err := os.Stat(UdevRulesFilename)
	return err == nil
}

// InstallUdevRules writes the standard blink(1) udev rules and reloads udev.
//
// The process must run as root. Library callers that are not root should show
// ShellInstallUdevRulesCommand to the user or re-exec through their own
// privilege flow.
func InstallUdevRules() error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("blink1: installing udev rules requires root; run: %s", ShellInstallUdevRulesCommand())
	}
	if err := os.WriteFile(UdevRulesFilename, []byte(UdevRules), 0o644); err != nil {
		return fmt.Errorf("blink1: write %s: %w", UdevRulesFilename, err)
	}
	for _, args := range [][]string{
		{"control", "--reload"},
		{"trigger"},
	} {
		cmd := exec.Command("udevadm", args...)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("blink1: udevadm %v: %w: %s", args, err, string(out))
		}
	}
	return nil
}

// EnsureUdevRules installs udev rules only when they are missing.
func EnsureUdevRules() error {
	if UdevRulesInstalled() {
		return nil
	}
	return InstallUdevRules()
}

// ShellInstallUdevRulesCommand returns a shell command equivalent to InstallUdevRules.
func ShellInstallUdevRulesCommand() string {
	return `sudo sh -c 'cat > /etc/udev/rules.d/51-blink1.rules <<EOF
` + UdevRules + `EOF
udevadm control --reload
udevadm trigger'`
}
