package main

import (
	"crypto/ed25519"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublish(t *testing.T) {
	seed := []byte(strings.Repeat("a", ed25519.SeedSize))
	pub := ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey)
	dir := t.TempDir()
	exe, key := filepath.Join(dir, "Xenkiz.exe"), filepath.Join(dir, "cle.txt")
	os.WriteFile(exe, []byte("XENKIZ-VERSION:9.0: "+hex.EncodeToString(pub)+"\n#XENKIZ-NOTES\n## 9.0\n- neuf\n## 8.0\n- vieux\n#XENKIZ-FIN"), 0o644)
	os.WriteFile(key, []byte(hex.EncodeToString(seed)+"\n"), 0o600)
	if v, err := publish(exe, key); err != nil || v != "9.0" {
		t.Fatal(v, err)
	}
	out, _ := os.ReadFile(filepath.Join(dir, "update.json"))
	if !strings.Contains(string(out), "neuf") || strings.Contains(string(out), "vieux") {
		t.Fatal(string(out))
	}
	os.WriteFile(key, []byte(strings.Repeat("00", ed25519.SeedSize)), 0o600)
	if _, err := publish(exe, key); err == nil {
		t.Fatal("mauvaise clé acceptée")
	}
}
