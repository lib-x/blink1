package main

import (
	"flag"
	"log"

	blink1 "github.com/lib-x/blink1"
)

func main() {
	deviceID := flag.String("id", "0", "Device index from blink1.List, or 8-digit serial number")
	colorText := flag.String("rgb", "ff00ff", "RGB color: RRGGBB, #RRGGBB, 0xRRGGBB, or R,G,B")
	millis := flag.Uint("millis", 300, "Fade duration in milliseconds")
	led := flag.Uint("led", 0, "LED number: 0=all, 1=top, 2=bottom, and so on")
	flag.Parse()

	color, err := blink1.ParseRGB(*colorText)
	if err != nil {
		log.Fatal(err)
	}

	dev, err := blink1.OpenByID(*deviceID)
	if err != nil {
		log.Fatal(err)
	}
	defer dev.Close()

	if err := dev.FadeToRGB(color.R, color.G, color.B, *millis, byte(*led)); err != nil {
		log.Fatal(err)
	}
}
