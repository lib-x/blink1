package blink1

import (
	"fmt"
	"strings"
)

// DeviceType identifies a blink(1) hardware generation.
type DeviceType int

const (
	DeviceUnknown DeviceType = iota
	DeviceMk1
	DeviceMk2
	DeviceMk3
	DeviceMk4
)

func (t DeviceType) String() string {
	switch t {
	case DeviceMk1:
		return "mk1"
	case DeviceMk2:
		return "mk2"
	case DeviceMk3:
		return "mk3"
	case DeviceMk4:
		return "mk4"
	default:
		return "unknown"
	}
}

// PatternMax returns the number of color-pattern slots for the device type.
func (t DeviceType) PatternMax() int {
	switch t {
	case DeviceMk1, DeviceMk2:
		return 16
	case DeviceMk3, DeviceMk4:
		return 32
	default:
		return 0
	}
}

// DeviceInfo describes one attached blink(1) device.
type DeviceInfo struct {
	Index        int
	Serial       string
	Type         DeviceType
	Bus          int
	Address      int
	Port         int
	Path         []int
	Manufacturer string
	Product      string
	Firmware     Version
}

// USBPath returns a stable gousb path selector such as "1.2.4".
func (i DeviceInfo) USBPath() string {
	if len(i.Path) == 0 {
		return ""
	}
	parts := make([]string, len(i.Path))
	for n, p := range i.Path {
		parts[n] = fmt.Sprint(p)
	}
	return strings.Join(parts, ".")
}

// String returns a compact human-readable device description.
func (i DeviceInfo) String() string {
	fw := ""
	if i.Firmware.Known() {
		fw = " fw:" + i.Firmware.String()
	}
	return fmt.Sprintf("id:%d serial:%s type:%s bus:%03d addr:%03d path:%s%s",
		i.Index, i.Serial, i.Type, i.Bus, i.Address, i.USBPath(), fw)
}

// Version is a blink(1) firmware version.
type Version struct {
	Major int
	Minor int
}

// Known reports whether the version was successfully read from hardware.
func (v Version) Known() bool {
	return v.Major != 0 || v.Minor != 0
}

func (v Version) String() string {
	if !v.Known() {
		return "unknown"
	}
	return fmt.Sprintf("v%d.%d", v.Major, v.Minor)
}

// PatternLine holds one color-pattern entry.
type PatternLine struct {
	R, G, B  byte
	FadeMs   uint
	Position byte
	LED      byte
}

// PlayState is the internal pattern-playback state.
type PlayState struct {
	Playing   bool
	PlayStart byte
	PlayEnd   byte
	PlayCount byte
	PlayPos   byte
}

// StartupParams holds the startup configuration for firmware v206+ and mk3+.
type StartupParams struct {
	BootMode  byte // 0=normal/off, 1=play pattern, 2=off on supported firmware
	PlayStart byte
	PlayEnd   byte
	PlayCount byte
}
