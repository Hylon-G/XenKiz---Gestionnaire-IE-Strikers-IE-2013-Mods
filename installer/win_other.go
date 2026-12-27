//go:build !windows

package main

import "fmt"

func browseFolder() string                        { return "" }
func shortcut(target, workDir, folder string) error { return nil }
func openWindow(url string)                        { fmt.Println("OPEN", url) }
