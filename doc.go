// Package blink1 controls ThingM blink(1) USB RGB LED devices.
//
// The package talks directly to the HID feature report protocol through
// github.com/google/gousb. It supports device enumeration, opening a selected
// device by index, serial number, USB bus/address, or USB path, and the mk1,
// mk2, mk3, and mk4 command families implemented by blink1-tool.
//
// Linux users normally need udev rules before non-root processes can access
// blink(1). See InstallUdevRules for the library helper and README.md for the
// equivalent shell commands.
package blink1
