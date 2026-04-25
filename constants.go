package blink1

import "github.com/google/gousb"

// USB device identifiers.
const (
	VendorID  gousb.ID = 0x27b8
	ProductID gousb.ID = 0x01ed
)

const (
	maxDevices = 32

	serialMk2Start uint32 = 0x20000000
	serialMk3Start uint32 = 0x30000000
	serialMk4Start uint32 = 0x40000000
)

// USB HID class control-transfer fields.
const (
	bmReqOut = 0x21 // Class | Interface | OUT
	bmReqIn  = 0xa1 // Class | Interface | IN

	hidSetReport = 0x09
	hidGetReport = 0x01

	rptMain = byte(0x01)
	rptMk3  = byte(0x02)

	reportTypeFeature = 3
	wIndex            = uint16(0)
)

// HID feature report buffers include the report ID in byte 0.
const (
	mainReportLen = 9  // blink1_report_size + report ID
	mk3ReportLen  = 61 // blink1_report2_size + report ID
	noteDataLen   = 50
)

// UdevRulesFilename is the standard blink(1) Linux udev rules destination.
const UdevRulesFilename = "/etc/udev/rules.d/51-blink1.rules"

// UdevRules is the rule used by blink1-tool for non-root USB access on Linux.
const UdevRules = `# Allow non-root access to ThingM blink(1) devices.
ATTRS{idVendor}=="27b8", ATTRS{idProduct}=="01ed", MODE:="666", GROUP="plugdev"
`
