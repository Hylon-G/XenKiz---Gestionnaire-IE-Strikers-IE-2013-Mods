package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSavePerAccount(t *testing.T) {
	m, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	m.UserDir = t.TempDir()
	live := filepath.Join(m.UserDir, "Wii", "title", "00010000", "5335534a", "data")
	file := filepath.Join(live, "save.bin")
	write := func(s string) { os.MkdirAll(live, 0o755); os.WriteFile(file, []byte(s), 0o644) }
	use := func(who, want string) {
		t.Helper()
		if err := m.useSave("S5SJHF", who); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(file); string(b) != want {
			t.Fatalf("%s : %q au lieu de %q", who, b, want)
		}
	}
	write("partie de Hylong")
	use("Hylong", "partie de Hylong")
	use("joueur", "")
	write("partie du joueur")
	use("autre", "")
	use("Hylong", "partie de Hylong")
	use("joueur", "partie du joueur")
	// Coupure au milieu d'un échange : rien n'est écrasé.
	m.SaveOwner["S5SJ"] = changing
	write("abîmée")
	use("Hylong", "partie de Hylong")
	use("joueur", "partie du joueur")
}
