package main

import (
	"log"
	"os/exec"
)

func muteSound() {
	cmd := exec.Command("powershell", "-c", "(New-Object -ComObject WScript.Shell).SendKeys([char]173)")
	err := cmd.Run()
	if err != nil {
		log.Printf("Ses kapatılırken hata: %v", err)
	}
}

func unmuteSound() {
	cmd := exec.Command("powershell", "-c", "(New-Object -ComObject WScript.Shell).SendKeys([char]174)")
	err := cmd.Run()
	if err != nil {
		log.Printf("Ses açılırken hata: %v", err)
	}
}