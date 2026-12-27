// Comptes locaux. Le seul compte admin est celui du propriétaire, intégré au programme :
// aucune inscription ni aucun fichier de configuration ne peut en créer un autre.
package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"
)

const ownerName = "Hylong"

// Seule l'empreinte du mot de passe propriétaire est conservée.
var (
	ownerSalt = "2eff0d6b1d9ca87dd289aa772f20a73f"
	ownerHash = "efb3afbca54215c88ea39f2efb83f4deb668f5e333eeabcc6fccc2b4b6d71732"
)

type Account struct {
	Name string `json:"name"`
	Salt string `json:"salt"`
	Hash string `json:"hash"`
}

var pseudoRe = regexp.MustCompile(`^[\p{L}\p{N}_.-]{3,20}$`)

var reserved = []string{ownerName, "admin", "administrateur", "xenkiz"}

func passwordHash(pw, salt string) string {
	k, _ := pbkdf2.Key(sha256.New, pw, []byte(salt), 600000, 32)
	return hex.EncodeToString(k)
}

func matches(pw, salt, hash string) bool {
	return subtle.ConstantTimeCompare([]byte(passwordHash(pw, salt)), []byte(hash)) == 1
}

func (m *Manager) account(name string) *Account {
	for _, a := range m.Accounts {
		if strings.EqualFold(a.Name, name) {
			return a
		}
	}
	return nil
}

// Register crée un compte joueur, jamais admin.
func (m *Manager) Register(name, pw, confirm string, accepted bool) error {
	name = strings.TrimSpace(name)
	switch {
	case !pseudoRe.MatchString(name):
		return errors.New("pseudo : 3 à 20 lettres, chiffres, point, tiret ou _")
	case slices.ContainsFunc(reserved, func(r string) bool { return strings.EqualFold(r, name) }) || m.account(name) != nil:
		return errors.New("ce pseudo est déjà pris")
	case len([]rune(pw)) < 6:
		return errors.New("mot de passe : 6 caractères minimum")
	case pw != confirm:
		return errors.New("les deux mots de passe sont différents")
	case !accepted:
		return errors.New("il faut accepter les conditions")
	}
	b := make([]byte, 16)
	rand.Read(b)
	salt := hex.EncodeToString(b)
	m.Accounts = append(m.Accounts, &Account{Name: name, Salt: salt, Hash: passwordHash(pw, salt)})
	return m.Save()
}

// Login renvoie le pseudo connecté et indique s'il s'agit du propriétaire.
func (m *Manager) Login(name, pw string) (string, bool, error) {
	name = strings.TrimSpace(name)
	if strings.EqualFold(name, ownerName) {
		if matches(pw, ownerSalt, ownerHash) {
			return ownerName, true, nil
		}
	} else if a := m.account(name); a != nil && matches(pw, a.Salt, a.Hash) {
		return a.Name, false, nil
	}
	time.Sleep(time.Second)
	return "", false, errors.New("pseudo ou mot de passe incorrect")
}
