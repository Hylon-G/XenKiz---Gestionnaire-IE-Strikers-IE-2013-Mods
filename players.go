// Profils des joueurs et une sauvegarde de jeu par compte.
package main

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type Player struct {
	Name    string `json:"name"`
	Avatar  string `json:"avatar,omitempty"`
	Seconds int64  `json:"seconds"`
	Last    string `json:"last,omitempty"`
	Game    string `json:"game,omitempty"`
	Wins    int    `json:"wins"`
	Losses  int    `json:"losses"`
}

func (m *Manager) player(name string) *Player {
	for _, p := range m.Players {
		if strings.EqualFold(p.Name, name) {
			return p
		}
	}
	p := &Player{Name: name}
	m.Players = append(m.Players, p)
	return p
}

// ranking : les joueurs, du plus grand temps de jeu au plus petit.
func (m *Manager) ranking() []Player {
	out := []Player{}
	for _, p := range m.Players {
		out = append(out, *p)
	}
	slices.SortStableFunc(out, func(a, b Player) int { return int(b.Seconds - a.Seconds) })
	return out
}

func (m *Manager) addPlayer(name, game string, start time.Time) {
	p := m.player(name)
	p.Seconds += int64(time.Since(start).Seconds())
	p.Last, p.Game = start.Format("02/01/2006 15:04"), game
}

func (m *Manager) SetAvatar(name, data string) error {
	raw, ok := strings.CutPrefix(data, "data:image/jpeg;base64,")
	if _, err := base64.StdEncoding.DecodeString(raw); !ok || err != nil || len(data) > 40000 {
		return errors.New("image refusée")
	}
	m.player(name).Avatar = data
	return m.Save()
}

func (m *Manager) AddResult(name, what string) error {
	p := m.player(name)
	switch what {
	case "win":
		p.Wins++
	case "loss":
		p.Losses++
	case "undo-win":
		p.Wins = max(0, p.Wins-1)
	case "undo-loss":
		p.Losses = max(0, p.Losses-1)
	default:
		return errors.New("résultat inconnu")
	}
	return m.Save()
}

// playedID est l'identifiant du jeu réellement lancé.
func (m *Manager) playedID(game string, mods bool) string {
	g := m.Games[game]
	if g == nil {
		return ""
	}
	id := g.ID
	if mods {
		for _, mod := range m.Mods {
			if mod.Game == game && mod.Enabled && mod.ISO != "" {
				if other := DiscID(mod.ISO); other != "" {
					id = other
				}
			}
		}
	}
	return id
}

const changing = "!" // échange interrompu : la sauvegarde en place n'appartient à personne

// useSave met en place la sauvegarde du joueur avant de lancer le jeu.
// Celle qui existait avant les comptes revient au propriétaire.
func (m *Manager) useSave(id, user string) error {
	dir := m.DolphinUserDir()
	if len(id) < 4 || dir == "" || user == "" {
		return nil
	}
	key := id[:4]
	owner := m.SaveOwner[key]
	if owner == "" {
		owner = ownerName
	}
	if strings.EqualFold(owner, user) {
		return nil
	}
	if dolphinRunning() {
		return errors.New("ferme Dolphin avant de changer de joueur")
	}
	live := filepath.Join(dir, "Wii", "title", "00010000", hex.EncodeToString([]byte(key)), "data")
	store := func(name string) string {
		return filepath.Join(m.Home, "comptes", hex.EncodeToString([]byte(strings.ToLower(name))), key)
	}
	if err := m.backupSave(dir, id); err != nil {
		return err
	}
	if owner != changing && isDir(live) {
		if err := replaceDir(live, store(owner)); err != nil {
			return err
		}
	}
	if m.SaveOwner == nil {
		m.SaveOwner = map[string]string{}
	}
	m.SaveOwner[key] = changing
	if err := m.Save(); err != nil {
		return err
	}
	if isDir(store(user)) {
		if err := replaceDir(store(user), live); err != nil {
			return err
		}
	} else if err := os.RemoveAll(live); err != nil { // nouveau joueur : partie vierge
		return err
	}
	m.SaveOwner[key] = user
	return m.Save()
}

// replaceDir remplace dst par une copie de src, sans perdre dst si la copie échoue.
func replaceDir(src, dst string) error {
	tmp := dst + ".nouveau"
	if err := os.RemoveAll(tmp); err != nil {
		return err
	}
	if err := os.CopyFS(tmp, os.DirFS(src)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	return os.Rename(tmp, dst)
}
