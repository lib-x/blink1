package main

import (
	"fmt"
	"log"

	blink1 "github.com/lib-x/blink1"
)

func main() {
	if blink1.UdevRulesInstalled() {
		fmt.Println("blink(1) udev rules are already installed.")
		return
	}
	if err := blink1.EnsureUdevRules(); err != nil {
		fmt.Println("Automatic install failed.")
		fmt.Println("Run this command instead:")
		fmt.Println(blink1.ShellInstallUdevRulesCommand())
		log.Fatal(err)
	}
	fmt.Println("blink(1) udev rules installed.")
}
