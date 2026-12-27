package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTournament(t *testing.T) {
	names := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p"}
	for n := 2; n <= 16; n++ {
		cup, err := newTournament(names[:n])
		if err != nil {
			t.Fatal(err)
		}
		for r := range cup.Rounds {
			for i, x := range cup.Rounds[r] {
				if x.Winner == "" {
					if err := cup.win(r, i, x.A); err != nil {
						t.Fatal(n, r, i, x, err)
					}
				}
			}
		}
		if cup.Rounds[len(cup.Rounds)-1][0].Winner == "" {
			t.Fatal("pas de vainqueur", n)
		}
	}
	for _, bad := range [][]string{{"seul"}, {"a", "A"}, names[:16:16]} {
		if len(bad) == 16 {
			bad = append(bad, "q")
		}
		if _, err := newTournament(bad); err == nil {
			t.Fatal("accepté", bad)
		}
	}
}

func TestSafetyAndConflicts(t *testing.T) {
	home := t.TempDir()
	m := &Manager{Home: home}
	m.UserDir = filepath.Join(home, "dolphin")
	live := liveSave(m.UserDir, "S5SJHF")
	os.MkdirAll(live, 0o755)
	save := filepath.Join(live, "save.bin")
	// La partie existante appartient au joueur testé : aucun échange de comptes.
	m.SaveOwner = map[string]string{"S5SJ": "toto"}
	os.WriteFile(save, []byte("avant"), 0o644)
	if err := m.safety("S5SJHF", "toto"); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(save, []byte("cassé"), 0o644)
	list := m.backups("toto", "S5SJHF")
	if len(list) != 1 || len(m.backups("autre", "S5SJHF")) != 0 {
		t.Fatal(list)
	}
	if err := m.restore("S5SJHF", "toto", list[0]); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(save); string(b) != "avant" || len(m.backups("toto", "S5SJHF")) != 2 {
		t.Fatal(string(b))
	}
	for i := 0; i < maxBackups+3; i++ {
		m.safety("S5SJHF", "toto")
	}
	if len(m.backups("toto", "S5SJHF")) != maxBackups {
		t.Fatal("anciennes copies non retirées")
	}
	m.Mods = []*Mod{{Name: "A", Game: "s13", Enabled: true, Textures: []string{"x/tex1_1.png"}},
		{Name: "B", Game: "s13", Enabled: true, Textures: []string{"y/TEX1_1.png", "y/tex1_2.png"}}}
	if c := m.conflicts("s13"); len(c) != 1 || c[0].Count != 1 {
		t.Fatal(c)
	}
}

func TestHistory(t *testing.T) {
	m := &Manager{Home: t.TempDir()}
	for _, what := range []string{"win", "win", "win", "loss", "win"} {
		if err := m.record("toto", what, "titi"); err != nil {
			t.Fatal(err)
		}
	}
	list, streak, best := m.history("toto")
	if len(list) != 5 || streak != 1 || best != 3 || m.player("toto").Wins != 4 {
		t.Fatal(len(list), streak, best)
	}
	m.record("toto", "undo-loss", "")
	if _, streak, _ := m.history("toto"); streak != 4 || m.player("toto").Losses != 0 {
		t.Fatal(streak)
	}
}
