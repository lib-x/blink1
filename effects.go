package blink1

import "time"

// Blink flashes the given color numTimes, blocking until complete.
func (d *Device) Blink(r, g, b byte, numTimes int, on, off time.Duration) error {
	for i := 0; i < numTimes; i++ {
		if err := d.SetRGBNow(r, g, b, 0); err != nil {
			return err
		}
		time.Sleep(on)
		if err := d.Off(); err != nil {
			return err
		}
		if i < numTimes-1 {
			time.Sleep(off)
		}
	}
	return nil
}

// FadeAndWait fades to a color and blocks until the fade is complete.
func (d *Device) FadeAndWait(r, g, b byte, fadeMs uint, led byte) error {
	if err := d.FadeToRGB(r, g, b, fadeMs, led); err != nil {
		return err
	}
	time.Sleep(time.Duration(fadeMs) * time.Millisecond)
	return nil
}
