package blink1

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/gousb"
)

// Device represents an open blink(1) USB device.
type Device struct {
	ctx  *gousb.Context
	dev  *gousb.Device
	done func()
	info DeviceInfo
}

type transport interface {
	sendReport([]byte) error
	recvReport([]byte) error
	deviceType() DeviceType
	patternMax() int
}

// Close releases USB resources. It is safe to call more than once.
func (d *Device) Close() error {
	var err error
	if d.done != nil {
		d.done()
		d.done = nil
	}
	if d.dev != nil {
		if closeErr := d.dev.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
		d.dev = nil
	}
	if d.ctx != nil {
		if closeErr := d.ctx.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
		d.ctx = nil
	}
	return err
}

// Info returns the metadata captured while opening this device.
func (d *Device) Info() DeviceInfo {
	return d.info
}

// Type returns the detected blink(1) hardware generation.
func (d *Device) Type() DeviceType {
	return d.info.Type
}

// IsMk2 reports whether this is a mk2-or-newer device.
func (d *Device) IsMk2() bool {
	return d.info.Type >= DeviceMk2
}

// IsMk3 reports whether this is a mk3-or-newer device.
func (d *Device) IsMk3() bool {
	return d.info.Type >= DeviceMk3
}

// PatternMax returns the maximum number of color-pattern slots.
func (d *Device) PatternMax() int {
	return d.patternMax()
}

func (d *Device) deviceType() DeviceType {
	return d.info.Type
}

func (d *Device) patternMax() int {
	if max := d.info.Type.PatternMax(); max > 0 {
		return max
	}
	return DeviceMk1.PatternMax()
}

func (d *Device) requireType(min DeviceType, feature string) error {
	if d.info.Type < min {
		return fmt.Errorf("blink1: %s requires %s or newer, got %s", feature, min, d.info.Type)
	}
	return nil
}

func (d *Device) sendReport(buf []byte) error {
	if d == nil || d.dev == nil {
		return fmt.Errorf("blink1: device is closed")
	}
	wv := uint16(reportTypeFeature<<8) | uint16(buf[0])
	n, err := d.dev.Control(bmReqOut, hidSetReport, wv, wIndex, buf)
	if err != nil {
		return fmt.Errorf("blink1: SET_REPORT 0x%02x: %w", buf[0], err)
	}
	if n != len(buf) {
		return fmt.Errorf("blink1: SET_REPORT sent %d, want %d", n, len(buf))
	}
	return nil
}

func (d *Device) recvReport(buf []byte) error {
	if d == nil || d.dev == nil {
		return fmt.Errorf("blink1: device is closed")
	}
	wv := uint16(reportTypeFeature<<8) | uint16(buf[0])
	n, err := d.dev.Control(bmReqIn, hidGetReport, wv, wIndex, buf)
	if err != nil {
		return fmt.Errorf("blink1: GET_REPORT 0x%02x: %w", buf[0], err)
	}
	if err := validateReportRead(n, len(buf)); err != nil {
		return fmt.Errorf("blink1: GET_REPORT 0x%02x: %w", buf[0], err)
	}
	return nil
}

func validateReportRead(got, want int) error {
	if got == want || got == want-1 {
		return nil
	}
	return fmt.Errorf("read %d, want %d", got, want)
}

func prepareDevice(dev *gousb.Device) (func(), error) {
	dev.SetAutoDetach(true)
	dev.ControlTimeout = 5 * time.Second
	_, done, err := dev.DefaultInterface()
	if err != nil {
		return nil, fmt.Errorf("claim interface: %w", err)
	}
	return done, nil
}

var newGousbContext = gousb.NewContext

func newUSBContext() (ctx *gousb.Context, err error) {
	defer func() {
		if r := recover(); r != nil {
			ctx = nil
			err = fmt.Errorf("blink1: initialize libusb: %v", r)
		}
	}()
	return newGousbContext(), nil
}

func newMainReport() []byte {
	buf := make([]byte, mainReportLen)
	buf[0] = rptMain
	return buf
}

func newMk3Report() []byte {
	buf := make([]byte, mk3ReportLen)
	buf[0] = rptMk3
	return buf
}

func fadeEncode(ms uint) (th, tl byte) {
	t := ms / 10
	return byte(t >> 8), byte(t)
}

func fadeDecode(th, tl byte) uint {
	return (uint(th)<<8 | uint(tl)) * 10
}
