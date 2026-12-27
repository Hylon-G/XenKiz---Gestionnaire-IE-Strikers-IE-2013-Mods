package main

import "testing"

func TestAccounts(t *testing.T) {
	m, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	salt, hash := ownerSalt, ownerHash
	defer func() { ownerSalt, ownerHash = salt, hash }()
	ownerSalt, ownerHash = "sel", passwordHash("proprio-test", "sel")

	if _, admin, err := m.Login("hylong", "proprio-test"); err != nil || !admin {
		t.Fatal("le propriétaire doit être admin", err)
	}
	for _, name := range []string{"Xenkiz", "XENKIZ", " admin ", "Hylong", "ab"} {
		if m.Register(name, "secret123", "secret123", true) == nil {
			t.Fatal("pseudo accepté :", name)
		}
	}
	if m.Register("joueur", "secret123", "autre123", true) == nil || m.Register("joueur", "secret123", "secret123", false) == nil {
		t.Fatal("inscription invalide acceptée")
	}
	if err := m.Register("joueur", "secret123", "secret123", true); err != nil {
		t.Fatal(err)
	}
	if _, admin, err := m.Login("joueur", "secret123"); err != nil || admin {
		t.Fatal("un joueur ne doit jamais être admin", err)
	}
	// Un compte « Hylong » ajouté à la main dans config.json reste sans effet.
	m.Accounts = append(m.Accounts, &Account{Name: "Hylong", Salt: "s", Hash: passwordHash("pirate123", "s")})
	if _, _, err := m.Login("Hylong", "pirate123"); err == nil {
		t.Fatal("faux compte propriétaire accepté")
	}
}
