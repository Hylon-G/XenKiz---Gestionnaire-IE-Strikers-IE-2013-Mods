package main

import (
	"os"
	"strings"
	"testing"
)

func TestChangelog(t *testing.T) {
	log := changelog()
	if len(log) == 0 || log[0].Version != appVersion || len(log[0].Items) == 0 {
		t.Fatal("notes.txt doit commencer par la version " + appVersion)
	}
	if b, _ := os.ReadFile("notes.txt"); !strings.HasPrefix(string(b), "#XENKIZ-NOTES") {
		t.Fatal("repère des notes absent")
	}
}
