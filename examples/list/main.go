package main

import (
	"fmt"
	"log"

	blink1 "github.com/lib-x/blink1"
)

func main() {
	devices, err := blink1.List()
	if err != nil {
		log.Fatal(err)
	}
	if len(devices) == 0 {
		fmt.Println("No blink(1) devices found.")
		return
	}
	for _, device := range devices {
		fmt.Println(device)
	}
}
