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

	version, err := dev.Version()
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("opened %s firmware:%s", dev.Info(), version)

	// Safe: write one RAM-only pattern line and play it once.
	// This changes the in-memory pattern until the device is unplugged or the
	// pattern is overwritten. It does not persist to flash.
	if err := dev.SetColorPatternLine(0, 0x11, 0x22, 0x33, 400); err != nil {
		log.Fatal(err)
	}
	if err := dev.PlayLoop(true, 0, 0, 1); err != nil {
		log.Fatal(err)
	}

	// Optional: persist the current RAM pattern to device flash.
	// Flash has finite write endurance, so do this only when the pattern should
	// survive unplug/replug. This is intentionally commented out.
	//
	// if err := dev.SaveColorPattern(); err != nil {
	// 	log.Fatal(err)
	// }

	// Optional mk3+: user notes are stored on the device.
	// This overwrites note slot 0, so read and preserve the previous value if it
	// matters for your application. This is intentionally commented out.
	//
	// if dev.IsMk3() {
	// 	oldNote, err := dev.ReadNote(0)
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	// 	_ = oldNote // Save this elsewhere if you need to restore it.
	//
	// 	if err := dev.WriteNote(0, []byte("hello from Go")); err != nil {
	// 		log.Fatal(err)
	// 	}
	// }

	// Dangerous mk3+: enter DFU bootloader mode.
	// The device disconnects from normal blink(1) mode and must be replugged or
	// handled with firmware update tooling. Keep this commented unless you are
	// intentionally doing firmware work.
	//
	// if dev.IsMk3() {
	// 	if err := dev.GoBootloader(); err != nil {
	// 		log.Fatal(err)
	// 	}
	// }

	// Irreversible mk3+: permanently lock software bootloader entry.
	// Do not run this in normal applications or tests. It is shown only so users
	// know the API exists and why it should be treated separately.
	//
	// if dev.IsMk3() {
	// 	if err := dev.LockBootloader(); err != nil {
	// 		log.Fatal(err)
	// 	}
	// }
}
