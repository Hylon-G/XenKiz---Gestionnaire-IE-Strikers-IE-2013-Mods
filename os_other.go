//go:build !windows

// Version de test hors Windows.
package main

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
)

func hideWindow(*exec.Cmd) {}

func pick(what string) string { return os.Getenv("SMM_PICK_" + what) }
func openWindow(url string)   { fmt.Println(url) }
func findDolphin() string     { return "" }
func dolphinRunning() bool    { return false }
func openLink(url string)     { fmt.Println("OPEN", url) }
func browserExe() string      { return "/usr/bin/google-chrome" }
func renameDolphinWindow(pid uint32) {}

var browserArgs = []string{"--no-sandbox"}

func main() {
	if v := os.Getenv("SMM_GB"); v != "" {
		gbAPI, httpsOK = v, func(*url.URL) bool { return true }
	}
	if v := os.Getenv("SMM_SITE"); v != "" {
		site = v
	}
	if v := os.Getenv("SMM_SIGNAL"); v != "" {
		signalURL, stunURL = v, ""
	}
	if err := run(os.Getenv("SMM_HOME")); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
