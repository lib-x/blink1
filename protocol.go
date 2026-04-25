package blink1

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/gousb"
)

// FadeToRGB fades to the given color over fadeMs milliseconds.
//
// led: 0=all LEDs, 1=LED#1, 2=LED#2, and so on for multi-LED devices.
func (d *Device) FadeToRGB(r, g, b byte, fadeMs uint, led byte) error {
	return fadeToRGB(d, r, g, b, fadeMs, led)
}

func fadeToRGB(t transport, r, g, b byte, fadeMs uint, led byte) error {
	th, tl := fadeEncode(fadeMs)
	buf := newMainReport()
	buf[1] = 'c'
	buf[2] = r
	buf[3] = g
	buf[4] = b
	buf[5] = th
	buf[6] = tl
	buf[7] = led
	return t.sendReport(buf)
}

// SetRGBNow sets the LED color immediately without a fade.
func (d *Device) SetRGBNow(r, g, b byte, led byte) error {
	return setRGBNow(d, r, g, b, led)
}

func setRGBNow(t transport, r, g, b byte, led byte) error {
	if led != 0 {
		return fadeToRGB(t, r, g, b, 0, led)
	}
	buf := newMainReport()
	buf[1] = 'n'
	buf[2] = r
	buf[3] = g
	buf[4] = b
	return t.sendReport(buf)
}

// Off turns all LEDs off.
func (d *Device) Off() error {
	return d.SetRGBNow(0, 0, 0, 0)
}

// White turns all LEDs full-on white.
func (d *Device) White() error {
	return d.SetRGBNow(255, 255, 255, 0)
}

// ReadRGBLine reads the current RGB color and fade duration for a LED.
func (d *Device) ReadRGBLine(led byte) (PatternLine, error) {
	return readRGB(d, led)
}

// ReadRGB reads the current RGB color for a LED.
func (d *Device) ReadRGB(led byte) (r, g, b byte, err error) {
	line, err := d.ReadRGBLine(led)
	if err != nil {
		return 0, 0, 0, err
	}
	return line.R, line.G, line.B, nil
}

func readRGB(t transport, led byte) (PatternLine, error) {
	buf := newMainReport()
	if t.deviceType() < DeviceMk2 {
		if err := t.recvReport(buf); err != nil {
			return PatternLine{}, err
		}
		return PatternLine{R: buf[2], G: buf[3], B: buf[4], FadeMs: fadeDecode(buf[5], buf[6])}, nil
	}
	buf[1] = 'r'
	buf[7] = led
	if err := t.sendReport(buf); err != nil {
		return PatternLine{}, err
	}
	if err := t.recvReport(buf); err != nil {
		return PatternLine{}, err
	}
	return PatternLine{
		R:      buf[2],
		G:      buf[3],
		B:      buf[4],
		FadeMs: fadeDecode(buf[5], buf[6]),
		LED:    buf[7],
	}, nil
}

// ReadEEPROM reads one byte from mk1 EEPROM.
func (d *Device) ReadEEPROM(addr byte) (byte, error) {
	buf := newMainReport()
	buf[1] = 'e'
	buf[2] = addr
	if err := d.sendReport(buf); err != nil {
		return 0, err
	}
	time.Sleep(50 * time.Millisecond)
	if err := d.recvReport(buf); err != nil {
		return 0, err
	}
	return buf[3], nil
}

// WriteEEPROM writes one byte to mk1 EEPROM.
func (d *Device) WriteEEPROM(addr, val byte) error {
	buf := newMainReport()
	buf[1] = 'E'
	buf[2] = addr
	buf[3] = val
	return d.sendReport(buf)
}

// SerialNumber returns the USB descriptor serial number captured at open time.
func (d *Device) SerialNumber() string {
	return d.info.Serial
}

// WriteSerialNumber writes an 8-hex-digit serial number to mk1 EEPROM.
//
// blink1-tool exposes this for completeness but notes that descriptor serial
// handling is more reliable than EEPROM serial access on old mk1 devices.
func (d *Device) WriteSerialNumber(serial string) error {
	bytes, err := parseSerialBytes(serial)
	if err != nil {
		return err
	}
	for i, value := range bytes {
		time.Sleep(50 * time.Millisecond)
		if err := d.WriteEEPROM(byte(2+i), value); err != nil {
			return fmt.Errorf("blink1: write serial byte %d: %w", i, err)
		}
	}
	return nil
}

func parseSerialBytes(serial string) ([4]byte, error) {
	serial = strings.TrimSpace(serial)
	if len(serial) != 8 || !isHex(serial) {
		return [4]byte{}, fmt.Errorf("blink1: serial number must be 8 hex digits")
	}
	var out [4]byte
	for i := 0; i < len(out); i++ {
		n, err := strconv.ParseUint(serial[i*2:i*2+2], 16, 8)
		if err != nil {
			return [4]byte{}, fmt.Errorf("blink1: parse serial number: %w", err)
		}
		out[i] = byte(n)
	}
	return out, nil
}

// Version reads the device firmware version.
func (d *Device) Version() (Version, error) {
	return readVersion(d)
}

// FirmwareVersion reads the device firmware version as major and minor values.
func (d *Device) FirmwareVersion() (major, minor int, err error) {
	version, err := d.Version()
	if err != nil {
		return 0, 0, err
	}
	return version.Major, version.Minor, nil
}

func readVersion(t transport) (Version, error) {
	buf := newMainReport()
	buf[1] = 'v'
	if err := t.sendReport(buf); err != nil {
		return Version{}, err
	}
	if err := t.recvReport(buf); err != nil {
		return Version{}, err
	}
	return decodeVersion(buf[3], buf[4]), nil
}

func decodeVersion(major, minor byte) Version {
	if major >= '0' && major <= '9' {
		major -= '0'
	}
	if minor >= '0' && minor <= '9' {
		minor -= '0'
	}
	return Version{Major: int(major), Minor: int(minor)}
}

// TestCommand sends the '!' diagnostic command and returns the raw response.
func (d *Device) TestCommand(reportID byte) ([]byte, error) {
	if reportID == 0 {
		reportID = rptMain
	}
	var buf []byte
	if reportID == rptMk3 {
		buf = newMk3Report()
	} else {
		buf = newMainReport()
		buf[0] = reportID
	}
	buf[1] = '!'
	if err := d.sendReport(buf); err != nil {
		return nil, err
	}
	time.Sleep(50 * time.Millisecond)
	if err := d.recvReport(buf); err != nil {
		return nil, err
	}
	return append([]byte(nil), buf...), nil
}

// SetLed selects which LED subsequent pattern-line writes affect.
func (d *Device) SetLed(led byte) error {
	buf := newMainReport()
	buf[1] = 'l'
	buf[2] = led
	return d.sendReport(buf)
}

// SetLedn is kept for compatibility with the original Go API spelling.
func (d *Device) SetLedn(led byte) error {
	return d.SetLed(led)
}

// SetLEDN is kept for compatibility with blink1-tool naming.
func (d *Device) SetLEDN(led byte) error {
	return d.SetLed(led)
}

// SetColorPatternLine writes one color-pattern entry.
func (d *Device) SetColorPatternLine(pos, r, g, b byte, fadeMs uint) error {
	return setColorPatternLine(d, pos, r, g, b, fadeMs)
}

func setColorPatternLine(t transport, pos, r, g, b byte, fadeMs uint) error {
	th, tl := fadeEncode(fadeMs)
	buf := newMainReport()
	buf[1] = 'P'
	buf[2] = r
	buf[3] = g
	buf[4] = b
	buf[5] = th
	buf[6] = tl
	buf[7] = pos
	return t.sendReport(buf)
}

// ReadColorPatternLine reads one color-pattern entry.
func (d *Device) ReadColorPatternLine(pos byte) (PatternLine, error) {
	return readColorPatternLine(d, pos)
}

func readColorPatternLine(t transport, pos byte) (PatternLine, error) {
	buf := newMainReport()
	buf[1] = 'R'
	buf[7] = pos
	if err := t.sendReport(buf); err != nil {
		return PatternLine{}, err
	}
	if err := t.recvReport(buf); err != nil {
		return PatternLine{}, err
	}
	return PatternLine{
		R:        buf[2],
		G:        buf[3],
		B:        buf[4],
		FadeMs:   fadeDecode(buf[5], buf[6]),
		Position: pos,
		LED:      buf[7],
	}, nil
}

// SaveColorPattern persists the RAM color pattern to flash.
func (d *Device) SaveColorPattern() error {
	return saveColorPattern(d)
}

func saveColorPattern(t transport) error {
	buf := newMainReport()
	buf[1] = 'W'
	buf[2] = 0xbe
	buf[3] = 0xef
	buf[4] = 0xca
	buf[5] = 0xfe
	err := t.sendReport(buf)
	if errors.Is(err, gousb.ErrorTimeout) {
		return nil
	}
	return err
}

// ClearColorPattern sets all pattern lines to black with a zero fade.
func (d *Device) ClearColorPattern() error {
	for i := 0; i < d.PatternMax(); i++ {
		if err := d.SetColorPatternLine(byte(i), 0, 0, 0, 0); err != nil {
			return fmt.Errorf("blink1: clear pattern pos %d: %w", i, err)
		}
	}
	return nil
}

// Play starts or stops pattern playback at a position.
func (d *Device) Play(on bool, pos byte) error {
	return d.PlayLoop(on, pos, 0, 0)
}

// PlayLoop starts or stops internal pattern playback.
func (d *Device) PlayLoop(on bool, start, end, count byte) error {
	return playLoop(d, on, start, end, count)
}

func playLoop(t transport, on bool, start, end, count byte) error {
	buf := newMainReport()
	buf[1] = 'p'
	if on {
		buf[2] = 1
	}
	buf[3] = start
	buf[4] = end
	buf[5] = count
	return t.sendReport(buf)
}

// ReadPlayState returns the current pattern-playback state.
func (d *Device) ReadPlayState() (PlayState, error) {
	buf := newMainReport()
	buf[1] = 'S'
	if err := d.sendReport(buf); err != nil {
		return PlayState{}, err
	}
	if err := d.recvReport(buf); err != nil {
		return PlayState{}, err
	}
	return PlayState{
		Playing:   buf[2] != 0,
		PlayStart: buf[3],
		PlayEnd:   buf[4],
		PlayCount: buf[5],
		PlayPos:   buf[6],
	}, nil
}

// ServerTickle sends or cancels the watchdog heartbeat.
func (d *Device) ServerTickle(on bool, timeoutMs uint, maintain bool, startPos, endPos byte) error {
	th, tl := fadeEncode(timeoutMs)
	buf := newMainReport()
	buf[1] = 'D'
	if on {
		buf[2] = 1
	}
	buf[3] = th
	buf[4] = tl
	if maintain {
		buf[5] = 1
	}
	buf[6] = startPos
	buf[7] = endPos
	return d.sendReport(buf)
}

// SetStartupParams writes startup parameters for firmware v206+ and mk3+.
func (d *Device) SetStartupParams(p StartupParams) error {
	buf := newMainReport()
	buf[1] = 'B'
	buf[2] = p.BootMode
	buf[3] = p.PlayStart
	buf[4] = p.PlayEnd
	buf[5] = p.PlayCount
	return d.sendReport(buf)
}

// GetStartupParams reads startup parameters for firmware v206+ and mk3+.
func (d *Device) GetStartupParams() (StartupParams, error) {
	buf := newMainReport()
	buf[1] = 'b'
	if err := d.sendReport(buf); err != nil {
		return StartupParams{}, err
	}
	if err := d.recvReport(buf); err != nil {
		return StartupParams{}, err
	}
	return StartupParams{
		BootMode:  buf[2],
		PlayStart: buf[3],
		PlayEnd:   buf[4],
		PlayCount: buf[5],
	}, nil
}

// GoBootloader asks mk3+ hardware to reset into DFU bootloader mode.
func (d *Device) GoBootloader() error {
	if err := d.requireType(DeviceMk3, "GoBootloader"); err != nil {
		return err
	}
	buf := newMk3Report()
	buf[1] = 'G'
	copy(buf[2:], []byte("oBoot"))
	if err := d.sendReport(buf); err != nil {
		return err
	}
	if err := d.recvReport(buf); err != nil {
		return err
	}
	if !bytes.Equal(buf[1:7], []byte("GOBOOT")) {
		return fmt.Errorf("blink1: bootloader response %q", string(buf[1:7]))
	}
	return nil
}

// LockBootloader permanently locks software bootloader entry on mk3+ hardware.
func (d *Device) LockBootloader() error {
	if err := d.requireType(DeviceMk3, "LockBootloader"); err != nil {
		return err
	}
	buf := newMk3Report()
	buf[1] = 'L'
	copy(buf[2:], []byte("ockBootload"))
	if err := d.sendReport(buf); err != nil {
		return err
	}
	if err := d.recvReport(buf); err != nil {
		return err
	}
	if !bytes.Equal(buf[1:7], []byte("LOCKED")) {
		return fmt.Errorf("blink1: lock bootloader response %q", string(buf[1:7]))
	}
	return nil
}

// WriteNote writes up to 50 bytes of arbitrary data to a mk3 note slot.
func (d *Device) WriteNote(noteID byte, data []byte) error {
	return writeNote(d, noteID, data)
}

func writeNote(t transport, noteID byte, data []byte) error {
	if t.deviceType() < DeviceMk3 {
		return fmt.Errorf("blink1: WriteNote requires %s or newer, got %s", DeviceMk3, t.deviceType())
	}
	if len(data) > noteDataLen {
		return fmt.Errorf("blink1: note data is %d bytes, max %d", len(data), noteDataLen)
	}
	buf := newMk3Report()
	buf[1] = 'F'
	buf[2] = noteID
	copy(buf[3:], data)
	return t.sendReport(buf)
}

// ReadNote reads a 50-byte mk3 note slot.
func (d *Device) ReadNote(noteID byte) ([]byte, error) {
	if err := d.requireType(DeviceMk3, "ReadNote"); err != nil {
		return nil, err
	}
	buf := newMk3Report()
	buf[1] = 'f'
	buf[2] = noteID
	if err := d.sendReport(buf); err != nil {
		return nil, err
	}
	if err := d.recvReport(buf); err != nil {
		return nil, err
	}
	return append([]byte(nil), buf[3:3+noteDataLen]...), nil
}

// GetUniqueID reads the raw mk3+ hardware unique identifier payload.
func (d *Device) GetUniqueID() ([]byte, error) {
	if err := d.requireType(DeviceMk3, "GetUniqueID"); err != nil {
		return nil, err
	}
	buf := newMk3Report()
	buf[1] = 'U'
	if err := d.sendReport(buf); err != nil {
		return nil, err
	}
	if err := d.recvReport(buf); err != nil {
		return nil, err
	}
	return append([]byte(nil), buf[2:]...), nil
}

// WritePattern writes a slice of PatternLines to the device.
func (d *Device) WritePattern(lines []PatternLine) error {
	for _, line := range lines {
		if line.LED != 0 {
			if err := d.SetLed(line.LED); err != nil {
				return fmt.Errorf("blink1: set LED for pattern pos %d: %w", line.Position, err)
			}
		}
		if err := d.SetColorPatternLine(line.Position, line.R, line.G, line.B, line.FadeMs); err != nil {
			return fmt.Errorf("blink1: write pattern pos %d: %w", line.Position, err)
		}
	}
	return nil
}

// ReadFullPattern downloads all pattern lines from the device.
func (d *Device) ReadFullPattern() ([]PatternLine, error) {
	max := d.PatternMax()
	lines := make([]PatternLine, 0, max)
	for i := 0; i < max; i++ {
		line, err := d.ReadColorPatternLine(byte(i))
		if err != nil {
			return nil, fmt.Errorf("blink1: read pattern pos %d: %w", i, err)
		}
		lines = append(lines, line)
	}
	return lines, nil
}
