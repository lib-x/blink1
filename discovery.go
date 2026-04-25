package blink1

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/google/gousb"
)

// List returns metadata for every attached blink(1) device.
//
// Firmware is best-effort: if a device cannot be opened, the returned
// DeviceInfo still contains descriptor metadata and a zero Firmware value.
func List() ([]DeviceInfo, error) {
	ctx, err := newUSBContext()
	if err != nil {
		return nil, err
	}
	defer ctx.Close()

	devs, err := ctx.OpenDevices(func(desc *gousb.DeviceDesc) bool {
		return desc.Vendor == VendorID && desc.Product == ProductID
	})
	if len(devs) == 0 && err != nil {
		return nil, fmt.Errorf("blink1: enumerate: %w", err)
	}

	infos := make([]DeviceInfo, 0, len(devs))
	for _, dev := range devs {
		info := deviceInfoFromUSB(len(infos), dev)
		if done, claimErr := prepareDevice(dev); claimErr == nil {
			if version, err := readVersion(devTransport{dev: dev, typ: info.Type}); err == nil {
				info.Firmware = version
				if typ := typeFromVersion(version); typ > info.Type {
					info.Type = typ
				}
			}
			done()
		}
		infos = append(infos, info)
		_ = dev.Close()
	}

	sortDeviceInfo(infos)
	for i := range infos {
		infos[i].Index = i
	}

	if err != nil {
		return infos, fmt.Errorf("blink1: enumerate: %w", err)
	}
	return infos, nil
}

// Count returns the number of attached blink(1) devices.
func Count() (int, error) {
	infos, err := List()
	return len(infos), err
}

// Open opens the first blink(1) device after sorting by serial/path.
func Open() (*Device, error) {
	return OpenByIndex(0)
}

// OpenByIndex opens the blink(1) device at the index returned by List.
func OpenByIndex(index int) (*Device, error) {
	if index < 0 {
		return nil, fmt.Errorf("blink1: device index must be non-negative, got %d", index)
	}
	return openWithSelector(func(i int, _ *gousb.Device, _ DeviceInfo) bool { return i == index }, fmt.Sprintf("index %d", index))
}

// OpenBySerial opens a blink(1) by its USB serial number.
func OpenBySerial(serial string) (*Device, error) {
	serial = strings.TrimSpace(serial)
	return openWithSelector(func(_ int, _ *gousb.Device, info DeviceInfo) bool {
		return strings.EqualFold(info.Serial, serial)
	}, "serial "+serial)
}

// OpenByBusAddress opens a blink(1) by USB bus and device address.
func OpenByBusAddress(bus, address int) (*Device, error) {
	return openWithSelector(func(_ int, _ *gousb.Device, info DeviceInfo) bool {
		return info.Bus == bus && info.Address == address
	}, fmt.Sprintf("bus/address %03d/%03d", bus, address))
}

// OpenByPath opens a blink(1) by gousb path, for example "1.2.4".
func OpenByPath(path string) (*Device, error) {
	want, err := parseUSBPath(path)
	if err != nil {
		return nil, err
	}
	return openWithSelector(func(_ int, _ *gousb.Device, info DeviceInfo) bool {
		return samePath(info.Path, want)
	}, "path "+path)
}

// OpenByInfo opens a device returned by List.
func OpenByInfo(info DeviceInfo) (*Device, error) {
	if info.Serial != "" {
		return OpenBySerial(info.Serial)
	}
	if info.Bus != 0 || info.Address != 0 {
		return OpenByBusAddress(info.Bus, info.Address)
	}
	if path := info.USBPath(); path != "" {
		return OpenByPath(path)
	}
	return OpenByIndex(info.Index)
}

// OpenByID opens by either a List index or a serial number.
//
// This mirrors blink1-tool's --id behavior: values up to 32 are indexes, and
// larger values are interpreted as 8-hex-digit serial numbers.
func OpenByID(id string) (*Device, error) {
	kind, value, err := classifyOpenID(id)
	if err != nil {
		return nil, err
	}
	if kind == "serial" {
		return OpenBySerial(fmt.Sprintf("%08x", value))
	}
	return OpenByIndex(int(value))
}

func classifyOpenID(id string) (kind string, value uint64, err error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return "", 0, fmt.Errorf("blink1: empty device id")
	}
	base := 0
	if len(id) == 8 && isHex(id) {
		base = 16
	}
	n, err := strconv.ParseUint(id, base, 32)
	if err != nil {
		return "", 0, fmt.Errorf("blink1: parse device id %q: %w", id, err)
	}
	if n > maxDevices {
		return "serial", n, nil
	}
	return "index", n, nil
}

func openWithSelector(match func(index int, dev *gousb.Device, info DeviceInfo) bool, label string) (*Device, error) {
	ctx, err := newUSBContext()
	if err != nil {
		return nil, err
	}
	devs, err := ctx.OpenDevices(func(desc *gousb.DeviceDesc) bool {
		return desc.Vendor == VendorID && desc.Product == ProductID
	})
	if len(devs) == 0 {
		ctx.Close()
		if err != nil {
			return nil, fmt.Errorf("blink1: enumerate: %w", err)
		}
		return nil, fmt.Errorf("blink1: no device found for %s", label)
	}

	sort.Slice(devs, func(i, j int) bool {
		a := deviceInfoFromUSB(0, devs[i])
		b := deviceInfoFromUSB(0, devs[j])
		return lessDeviceInfo(a, b)
	})

	var selected *gousb.Device
	var selectedInfo DeviceInfo
	for i, dev := range devs {
		info := deviceInfoFromUSB(i, dev)
		if selected == nil && match(i, dev, info) {
			selected = dev
			selectedInfo = info
			continue
		}
		_ = dev.Close()
	}

	if selected == nil {
		ctx.Close()
		if err != nil {
			return nil, fmt.Errorf("blink1: enumerate: %w", err)
		}
		return nil, fmt.Errorf("blink1: no device found for %s", label)
	}

	done, claimErr := prepareDevice(selected)
	if claimErr != nil {
		_ = selected.Close()
		_ = ctx.Close()
		return nil, fmt.Errorf("blink1: open %s: %w", label, claimErr)
	}

	d := &Device{ctx: ctx, dev: selected, done: done, info: selectedInfo}
	if version, err := d.Version(); err == nil {
		d.info.Firmware = version
		if typ := typeFromVersion(version); typ > d.info.Type {
			d.info.Type = typ
		}
	}
	return d, nil
}

func deviceInfoFromUSB(index int, dev *gousb.Device) DeviceInfo {
	desc := dev.Desc
	serial, _ := dev.SerialNumber()
	manufacturer, _ := dev.Manufacturer()
	product, _ := dev.Product()
	return DeviceInfo{
		Index:        index,
		Serial:       serial,
		Type:         typeFromSerial(serial),
		Bus:          desc.Bus,
		Address:      desc.Address,
		Port:         desc.Port,
		Path:         append([]int(nil), desc.Path...),
		Manufacturer: manufacturer,
		Product:      product,
	}
}

func sortDeviceInfo(infos []DeviceInfo) {
	sort.Slice(infos, func(i, j int) bool {
		return lessDeviceInfo(infos[i], infos[j])
	})
}

func lessDeviceInfo(a, b DeviceInfo) bool {
	if a.Serial != "" && b.Serial != "" && !strings.EqualFold(a.Serial, b.Serial) {
		return strings.ToLower(a.Serial) < strings.ToLower(b.Serial)
	}
	if a.Bus != b.Bus {
		return a.Bus < b.Bus
	}
	if a.Address != b.Address {
		return a.Address < b.Address
	}
	return a.USBPath() < b.USBPath()
}

func typeFromSerial(serial string) DeviceType {
	serial = strings.TrimSpace(serial)
	if len(serial) < 8 {
		return DeviceMk1
	}
	n, err := strconv.ParseUint(serial, 16, 32)
	if err != nil {
		return DeviceMk1
	}
	switch {
	case uint32(n) >= serialMk4Start:
		return DeviceMk4
	case uint32(n) >= serialMk3Start:
		return DeviceMk3
	case uint32(n) >= serialMk2Start:
		return DeviceMk2
	default:
		return DeviceMk1
	}
}

func typeFromVersion(v Version) DeviceType {
	switch {
	case v.Major >= 4:
		return DeviceMk4
	case v.Major >= 3:
		return DeviceMk3
	case v.Major >= 2:
		return DeviceMk2
	case v.Known():
		return DeviceMk1
	default:
		return DeviceUnknown
	}
}

func parseUSBPath(path string) ([]int, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, fmt.Errorf("blink1: empty USB path")
	}
	parts := strings.FieldsFunc(path, func(r rune) bool {
		return r == '.' || r == '/' || r == '-' || r == ':'
	})
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("blink1: parse USB path %q: %w", path, err)
		}
		out = append(out, n)
	}
	return out, nil
}

func samePath(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func isHex(s string) bool {
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
		case r >= 'a' && r <= 'f':
		case r >= 'A' && r <= 'F':
		default:
			return false
		}
	}
	return true
}

type devTransport struct {
	dev *gousb.Device
	typ DeviceType
}

func (t devTransport) sendReport(buf []byte) error {
	wv := uint16(reportTypeFeature<<8) | uint16(buf[0])
	n, err := t.dev.Control(bmReqOut, hidSetReport, wv, wIndex, buf)
	if err != nil {
		return err
	}
	if n != len(buf) {
		return fmt.Errorf("SET_REPORT sent %d, want %d", n, len(buf))
	}
	return nil
}

func (t devTransport) recvReport(buf []byte) error {
	wv := uint16(reportTypeFeature<<8) | uint16(buf[0])
	n, err := t.dev.Control(bmReqIn, hidGetReport, wv, wIndex, buf)
	if err != nil {
		return err
	}
	if err := validateReportRead(n, len(buf)); err != nil {
		return err
	}
	return nil
}

func (t devTransport) deviceType() DeviceType { return t.typ }
func (t devTransport) patternMax() int        { return t.typ.PatternMax() }
