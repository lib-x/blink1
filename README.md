# blink1

Go library for ThingM blink(1) USB RGB LED devices.

The package talks to the HID feature-report protocol through
[`github.com/google/gousb`](https://github.com/google/gousb). It covers the
core blink1-tool protocol surface: RGB fades, immediate color updates, pattern
read/write/playback, server tickle, firmware/version queries, startup
parameters, mk3 notes, mk3 unique ID, and bootloader commands.

## Install

```sh
go get github.com/lib-x/blink1
```

On Linux, install udev rules before running as a normal user:

```sh
go run ./examples/udev
```

If the process is not running as root, the example prints the equivalent `sudo`
command. The rule installed is:

```udev
ATTRS{idVendor}=="27b8", ATTRS{idProduct}=="01ed", MODE:="666", GROUP="plugdev"
```

## Usage

```go
package main

import (
	"log"

	blink1 "github.com/lib-x/blink1"
)

func main() {
	dev, err := blink1.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer dev.Close()

	if err := dev.FadeToRGB(255, 0, 255, 300, 0); err != nil {
		log.Fatal(err)
	}
}
```

List devices:

```go
devices, err := blink1.List()
if err != nil {
	log.Fatal(err)
}
for _, device := range devices {
	fmt.Println(device)
}
```

Open a selected device:

```go
dev, err := blink1.OpenByIndex(0)
dev, err = blink1.OpenBySerial("30000001")
dev, err = blink1.OpenByBusAddress(1, 7)
dev, err = blink1.OpenByPath("1.2.4")
dev, err = blink1.OpenByID("0")        // index
dev, err = blink1.OpenByID("30000001") // serial
dev, err = blink1.OpenByInfo(devices[0])
```

Library callers can also initialize udev rules directly:

```go
if err := blink1.EnsureUdevRules(); err != nil {
	log.Println(err)
}
```

## Examples

```sh
go run ./examples/list
go run ./examples/fade --id 0 --rgb ff9900 --millis 500 --led 0
go run ./examples/udev
go run ./examples/advanced
```

The advanced example includes commented code for `SaveColorPattern`, mk3 user
notes, `GoBootloader`, and `LockBootloader`. Those calls are not enabled by
default because they either persist data, disconnect the device, or are
irreversible.

## Protocol Notes

The standard HID feature report uses report ID `0x01` and a 9-byte transfer
buffer including the report ID:

```text
[0] report ID 0x01
[1] command byte
[2..8] command arguments, zero-padded
```

The mk3 extended report uses report ID `0x02` and a 61-byte transfer buffer.
Note slots contain 50 bytes of user data, matching the current blink1-tool C
implementation.

## Development

Run the hardware-free protocol and parser tests:

```sh
go test ./...
```

Run the opt-in hardware test after plugging in a blink(1):

```sh
BLINK1_HARDWARE=1 go test -run TestHardwareBlink1 -v
```

The default hardware test covers enumeration, open-by-ID, firmware version,
RGB write/read, mk2 LED addressing, RAM pattern read/write/restore, playback
state, server tickle, and safe read-only generation-specific calls. It does not
write flash and does not enter bootloader mode.

Optional environment variables:

```sh
BLINK1_ID=0              # index or serial, default 0
BLINK1_RGB=003300       # low-brightness green, default 003300
BLINK1_FADE_RGB=000033  # low-brightness blue for fade test
BLINK1_LED=0            # 0=all LEDs
BLINK1_MILLIS=200       # fade duration
BLINK1_PATTERN_POS=31   # RAM pattern slot to test; default is last slot
BLINK1_KEEP_COLOR=1     # skip cleanup Off()
```

Additional opt-in hardware tests:

```sh
BLINK1_HARDWARE=1 BLINK1_TEST_SAVE_PATTERN=1 go test -run TestHardwareBlink1/save_pattern_flash_opt_in -v
BLINK1_HARDWARE=1 BLINK1_TEST_NOTE=1 go test -run TestHardwareBlink1/mk3_note_round_trip_opt_in -v
```

`SaveColorPattern` writes the current RAM pattern to device flash so it persists
after unplugging. Use it sparingly; flash has finite write endurance. Bootloader
commands are intentionally not part of the test suite: `GoBootloader` makes the
device disconnect and enter firmware-update mode, and `LockBootloader` is a
permanent safety-sensitive operation on supported mk3+ devices.
