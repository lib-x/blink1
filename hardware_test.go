package blink1_test

import (
	"bytes"
	"os"
	"strconv"
	"testing"
	"time"

	blink1 "github.com/lib-x/blink1"
)

func TestHardwareBlink1(t *testing.T) {
	if os.Getenv("BLINK1_HARDWARE") != "1" {
		t.Skip("set BLINK1_HARDWARE=1 to run the blink(1) hardware test")
	}

	devices, err := blink1.List()
	if err != nil {
		t.Fatalf("List() failed: %v", err)
	}
	if len(devices) == 0 {
		t.Fatal("List() returned no blink(1) devices")
	}
	t.Logf("found %d blink(1) device(s)", len(devices))
	for _, info := range devices {
		t.Logf("device: %s", info)
	}

	deviceID := envOrDefault("BLINK1_ID", "0")
	dev, err := blink1.OpenByID(deviceID)
	if err != nil {
		t.Fatalf("OpenByID(%q) failed: %v", deviceID, err)
	}
	t.Cleanup(func() {
		_ = dev.PlayLoop(false, 0, 0, 0)
		_ = dev.ServerTickle(false, 0, false, 0, 0)
		if os.Getenv("BLINK1_KEEP_COLOR") != "1" {
			if err := dev.Off(); err != nil {
				t.Logf("Off() cleanup failed: %v", err)
			}
		}
		if err := dev.Close(); err != nil {
			t.Logf("Close() failed: %v", err)
		}
	})

	version, err := dev.Version()
	if err != nil {
		t.Fatalf("Version() failed: %v", err)
	}
	t.Logf("opened device: %s firmware:%s", dev.Info(), version)

	t.Run("metadata", func(t *testing.T) {
		if dev.Info().Serial == "" {
			t.Fatal("device serial is empty")
		}
		if dev.PatternMax() <= 0 {
			t.Fatalf("PatternMax() = %d, want positive", dev.PatternMax())
		}
		if dev.Type() == blink1.DeviceUnknown {
			t.Fatal("device type is unknown")
		}
	})

	t.Run("set_rgb_now_round_trip", func(t *testing.T) {
		testColor := mustParseRGB(t, envOrDefault("BLINK1_RGB", "003300"))
		readLED := byte(0)
		if dev.IsMk2() {
			readLED = 1
		}
		if err := dev.SetRGBNow(testColor.R, testColor.G, testColor.B, 0); err != nil {
			t.Fatalf("SetRGBNow() failed: %v", err)
		}
		time.Sleep(100 * time.Millisecond)
		got, err := dev.ReadRGBLine(readLED)
		if err != nil {
			t.Fatalf("ReadRGBLine(%d) failed: %v", readLED, err)
		}
		assertRGB(t, got, testColor, "ReadRGBLine after SetRGBNow")
	})

	t.Run("fade_rgb_round_trip", func(t *testing.T) {
		testColor := mustParseRGB(t, envOrDefault("BLINK1_FADE_RGB", "000033"))
		led, err := envByte("BLINK1_LED", 0)
		if err != nil {
			t.Fatal(err)
		}
		millis, err := envUint("BLINK1_MILLIS", 200)
		if err != nil {
			t.Fatal(err)
		}
		readLED := led
		if readLED == 0 && dev.IsMk2() {
			readLED = 1
		}
		if err := dev.FadeToRGB(testColor.R, testColor.G, testColor.B, millis, led); err != nil {
			t.Fatalf("FadeToRGB() failed: %v", err)
		}
		time.Sleep(time.Duration(millis+150) * time.Millisecond)
		got, err := dev.ReadRGBLine(readLED)
		if err != nil {
			t.Fatalf("ReadRGBLine(%d) failed: %v", readLED, err)
		}
		assertRGB(t, got, testColor, "ReadRGBLine after FadeToRGB")
	})

	t.Run("mk2_led_addressing", func(t *testing.T) {
		if !dev.IsMk2() {
			t.Skip("device is not mk2 or newer")
		}
		if err := dev.SetRGBNow(0, 0, 0, 0); err != nil {
			t.Fatalf("clear all LEDs failed: %v", err)
		}
		if err := dev.SetRGBNow(0x22, 0, 0, 1); err != nil {
			t.Fatalf("set LED 1 failed: %v", err)
		}
		if err := dev.SetRGBNow(0, 0, 0x22, 2); err != nil {
			t.Fatalf("set LED 2 failed: %v", err)
		}
		time.Sleep(100 * time.Millisecond)
		led1, err := dev.ReadRGBLine(1)
		if err != nil {
			t.Fatalf("ReadRGBLine(1) failed: %v", err)
		}
		led2, err := dev.ReadRGBLine(2)
		if err != nil {
			t.Fatalf("ReadRGBLine(2) failed: %v", err)
		}
		assertRGB(t, led1, blink1.RGB{R: 0x22}, "LED 1")
		assertRGB(t, led2, blink1.RGB{B: 0x22}, "LED 2")
	})

	t.Run("pattern_ram_round_trip", func(t *testing.T) {
		pos, err := envPatternPos(dev, "BLINK1_PATTERN_POS")
		if err != nil {
			t.Fatal(err)
		}
		original, err := dev.ReadColorPatternLine(pos)
		if err != nil {
			t.Fatalf("ReadColorPatternLine(%d) before write failed: %v", pos, err)
		}
		t.Cleanup(func() {
			if err := dev.SetColorPatternLine(pos, original.R, original.G, original.B, original.FadeMs); err != nil {
				t.Logf("restore pattern line %d failed: %v", pos, err)
			}
		})

		want := blink1.PatternLine{R: 0x11, G: 0x22, B: 0x33, FadeMs: 400, Position: pos}
		if err := dev.SetLed(0); err != nil {
			t.Fatalf("SetLed(0) failed: %v", err)
		}
		if err := dev.SetColorPatternLine(want.Position, want.R, want.G, want.B, want.FadeMs); err != nil {
			t.Fatalf("SetColorPatternLine(%d) failed: %v", pos, err)
		}
		got, err := dev.ReadColorPatternLine(pos)
		if err != nil {
			t.Fatalf("ReadColorPatternLine(%d) after write failed: %v", pos, err)
		}
		if got.R != want.R || got.G != want.G || got.B != want.B || got.FadeMs != want.FadeMs {
			t.Fatalf("pattern line = %+v, want RGB #%02x%02x%02x fade %dms", got, want.R, want.G, want.B, want.FadeMs)
		}
		t.Logf("pattern line %d readback LED field: %d", pos, got.LED)
	})

	t.Run("playback_state", func(t *testing.T) {
		if err := dev.PlayLoop(false, 0, 0, 0); err != nil {
			t.Fatalf("PlayLoop(false) failed: %v", err)
		}
		state, err := dev.ReadPlayState()
		if err != nil {
			t.Fatalf("ReadPlayState() after stop failed: %v", err)
		}
		if state.Playing {
			t.Fatalf("playing = true after stop: %+v", state)
		}

		pos, err := envPatternPos(dev, "BLINK1_PATTERN_POS")
		if err != nil {
			t.Fatal(err)
		}
		if err := dev.PlayLoop(true, pos, pos, 1); err != nil {
			t.Fatalf("PlayLoop(true, %d, %d, 1) failed: %v", pos, pos, err)
		}
		time.Sleep(100 * time.Millisecond)
		state, err = dev.ReadPlayState()
		if err != nil {
			t.Fatalf("ReadPlayState() after play failed: %v", err)
		}
		t.Logf("play state after one-shot play: %+v", state)
		if err := dev.PlayLoop(false, 0, 0, 0); err != nil {
			t.Fatalf("PlayLoop(false) cleanup failed: %v", err)
		}
	})

	t.Run("server_tickle", func(t *testing.T) {
		if err := dev.ServerTickle(true, 1000, true, 0, 0); err != nil {
			t.Fatalf("ServerTickle(true) failed: %v", err)
		}
		time.Sleep(50 * time.Millisecond)
		if err := dev.ServerTickle(false, 0, false, 0, 0); err != nil {
			t.Fatalf("ServerTickle(false) failed: %v", err)
		}
	})

	t.Run("startup_params_read", func(t *testing.T) {
		if !supportsStartupParams(dev, version) {
			t.Skipf("startup params need firmware v2.6+ or mk3+, got %s/%s", dev.Type(), version)
		}
		params, err := dev.GetStartupParams()
		if err != nil {
			t.Fatalf("GetStartupParams() failed: %v", err)
		}
		t.Logf("startup params: %+v", params)
	})

	t.Run("mk3_unique_id", func(t *testing.T) {
		if !dev.IsMk3() {
			t.Skip("device is not mk3 or newer")
		}
		id, err := dev.GetUniqueID()
		if err != nil {
			t.Fatalf("GetUniqueID() failed: %v", err)
		}
		if len(id) == 0 {
			t.Fatal("GetUniqueID() returned an empty payload")
		}
		t.Logf("unique ID payload length: %d", len(id))
	})

	t.Run("mk3_note_round_trip_opt_in", func(t *testing.T) {
		if os.Getenv("BLINK1_TEST_NOTE") != "1" {
			t.Skip("set BLINK1_TEST_NOTE=1 to write and restore a mk3 note slot")
		}
		if !dev.IsMk3() {
			t.Skip("device is not mk3 or newer")
		}
		noteID, err := envByte("BLINK1_NOTE_ID", 0)
		if err != nil {
			t.Fatal(err)
		}
		original, err := dev.ReadNote(noteID)
		if err != nil {
			t.Fatalf("ReadNote(%d) before write failed: %v", noteID, err)
		}
		t.Cleanup(func() {
			if err := dev.WriteNote(noteID, original); err != nil {
				t.Logf("restore note %d failed: %v", noteID, err)
			}
		})
		want := []byte("blink1 hardware test")
		if err := dev.WriteNote(noteID, want); err != nil {
			t.Fatalf("WriteNote(%d) failed: %v", noteID, err)
		}
		got, err := dev.ReadNote(noteID)
		if err != nil {
			t.Fatalf("ReadNote(%d) after write failed: %v", noteID, err)
		}
		if !bytes.Equal(got[:len(want)], want) {
			t.Fatalf("note prefix = %q, want %q", got[:len(want)], want)
		}
	})

	t.Run("save_pattern_flash_opt_in", func(t *testing.T) {
		if os.Getenv("BLINK1_TEST_SAVE_PATTERN") != "1" {
			t.Skip("set BLINK1_TEST_SAVE_PATTERN=1 to write RAM pattern to flash")
		}
		if err := dev.SaveColorPattern(); err != nil {
			t.Fatalf("SaveColorPattern() failed: %v", err)
		}
	})
}

func mustParseRGB(t *testing.T, value string) blink1.RGB {
	t.Helper()
	color, err := blink1.ParseRGB(value)
	if err != nil {
		t.Fatalf("ParseRGB(%q) failed: %v", value, err)
	}
	return color
}

func assertRGB(t *testing.T, got blink1.PatternLine, want blink1.RGB, label string) {
	t.Helper()
	if got.R != want.R || got.G != want.G || got.B != want.B {
		t.Fatalf("%s = #%02x%02x%02x, want #%02x%02x%02x",
			label, got.R, got.G, got.B, want.R, want.G, want.B)
	}
}

func supportsStartupParams(dev *blink1.Device, version blink1.Version) bool {
	return dev.IsMk3() || version.Major > 2 || (version.Major == 2 && version.Minor >= 6)
}

func envPatternPos(dev *blink1.Device, key string) (byte, error) {
	fallback := byte(dev.PatternMax() - 1)
	return envByte(key, fallback)
}

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envByte(key string, fallback byte) (byte, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	n, err := strconv.ParseUint(value, 0, 8)
	if err != nil {
		return 0, err
	}
	return byte(n), nil
}

func envUint(key string, fallback uint) (uint, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}
	n, err := strconv.ParseUint(value, 0, 0)
	if err != nil {
		return 0, err
	}
	return uint(n), nil
}
