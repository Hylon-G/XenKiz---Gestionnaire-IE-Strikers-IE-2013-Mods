package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlayer2ConfigRestored(t *testing.T) {
	user := t.TempDir()
	cfg := filepath.Join(user, "Config")
	os.MkdirAll(cfg, 0o755)
	wii := filepath.Join(cfg, "WiimoteNew.ini")
	orig := "[Wiimote1]\nSource = 1\n[Wiimote2]\nSource = 0\n[BalanceBoard]\nSource = 0\n"
	os.WriteFile(wii, []byte(orig), 0o644)
	m := &Manager{Home: t.TempDir()}
	m.UserDir = user
	for _, kind := range []string{"classic", "nunchuk", "wiimote"} {
		if err := m.ConfigurePlayer2(kind, 4321); err != nil {
			t.Fatal(err)
		}
		got, _ := os.ReadFile(wii)
		if !strings.Contains(string(got), "Device = DSUClient/0/SMM") || !strings.Contains(string(got), "[Wiimote1]\nSource = 1") {
			t.Fatalf("%s : %s", kind, got)
		}
		dsuIni, _ := os.ReadFile(filepath.Join(cfg, "DSUClient.ini"))
		if !strings.Contains(string(dsuIni), "SMM:127.0.0.1:4321;") {
			t.Fatalf("DSUClient.ini : %s", dsuIni)
		}
		if err := m.RestorePlayer2(); err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile(wii); string(got) != orig {
			t.Fatalf("non restauré : %q", got)
		}
	}
	if m.ConfigurePlayer2("volant", 1) == nil {
		t.Fatal("type inconnu accepté")
	}
}
