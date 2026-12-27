package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdmin(t *testing.T) {
	m, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m.UserDir = t.TempDir()
	ini := filepath.Join(m.UserDir, "GameSettings", "S5SJHF.ini")
	os.MkdirAll(filepath.Dir(ini), 0o755)
	orig := "[Gecko]\n$Perso\n04000000 00000001\n[Gecko_Enabled]\n$Perso\n"
	os.WriteFile(ini, []byte(orig), 0o644)
	save := filepath.Join(m.UserDir, "Wii", "title", "00010000", "5335534a", "data")
	os.MkdirAll(save, 0o755)
	os.WriteFile(filepath.Join(save, "save.bin"), []byte("x"), 0o644)
	for range 2 {
		if err := m.SetCodes([]string{"s13money", "inconnu"}); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(ini)
	if strings.Count(string(b), "$XA ") != 2 || !strings.Contains(string(b), "$Perso") || len(m.Admin.Codes) != 1 {
		t.Fatal(string(b))
	}
	if c, _ := filepath.Glob(filepath.Join(m.Home, "sauvegardes", "*", "save.bin")); len(c) == 0 {
		t.Fatal("partie non copiée")
	}
	m.Games["s13"].ID = "S5SJHF"
	if !m.cheatsOn("s13") || m.cheatsOn("s1") {
		t.Fatal("cheatsOn")
	}
	if err := m.SetCodes(nil); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(ini); string(b) != orig || m.cheatsOn("s13") {
		t.Fatalf("%q", b)
	}
}
