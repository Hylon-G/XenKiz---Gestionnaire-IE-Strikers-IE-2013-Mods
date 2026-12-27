// Outils (secours, conflits, diagnostic), tournoi, historique, succès et ambiance.
package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// ---------- Sauvegarde de secours ----------

const maxBackups = 15

func (m *Manager) backupDir(user, id string) string {
	return filepath.Join(m.Home, "secours", hex.EncodeToString([]byte(strings.ToLower(user))), id[:4])
}

func liveSave(userDir, id string) string {
	return filepath.Join(userDir, "Wii", "title", "00010000", hex.EncodeToString([]byte(id[:4])), "data")
}

// safety copie la partie du joueur et ne garde que les dernières copies.
func (m *Manager) safety(id, user string) error {
	dir := m.DolphinUserDir()
	if len(id) < 4 || dir == "" || user == "" || !isDir(liveSave(dir, id)) {
		return nil
	}
	root := m.backupDir(user, id)
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	dst, err := os.MkdirTemp(root, time.Now().Format("20060102-150405.000")+"-")
	if err != nil {
		return err
	}
	if err := os.CopyFS(dst, os.DirFS(liveSave(dir, id))); err != nil {
		os.RemoveAll(dst)
		return err
	}
	names := m.backups(user, id)
	for _, old := range names[min(len(names), maxBackups):] {
		os.RemoveAll(filepath.Join(root, old))
	}
	return nil
}

// backups : les copies du joueur, la plus récente en premier.
func (m *Manager) backups(user, id string) []string {
	out := []string{}
	if len(id) < 4 || user == "" {
		return out
	}
	entries, _ := os.ReadDir(m.backupDir(user, id))
	for _, e := range entries {
		if e.IsDir() {
			out = append(out, e.Name())
		}
	}
	slices.Sort(out)
	slices.Reverse(out)
	return out
}

// restore remet une copie ; la partie actuelle est d'abord sauvegardée.
func (m *Manager) restore(id, user, name string) error {
	if !slices.Contains(m.backups(user, id), name) {
		return errors.New("copie introuvable")
	}
	if err := m.useSave(id, user); err != nil {
		return err
	}
	// Lue avant la nouvelle copie, qui peut effacer la plus ancienne.
	tmp, err := os.MkdirTemp("", "xenkiz-secours")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.CopyFS(tmp, os.DirFS(filepath.Join(m.backupDir(user, id), name))); err != nil {
		return err
	}
	if err := m.safety(id, user); err != nil {
		return err
	}
	live := liveSave(m.DolphinUserDir(), id)
	if err := os.MkdirAll(filepath.Dir(live), 0o755); err != nil {
		return err
	}
	return replaceDir(tmp, live)
}

// ---------- Conflits entre mods ----------

type conflict struct {
	A     string `json:"a"`
	B     string `json:"b"`
	Count int    `json:"count"`
	File  string `json:"file"`
}

// modFiles : les fichiers qu'un mod remplace dans le jeu.
func (m *Manager) modFiles(mod *Mod) map[string]bool {
	out := map[string]bool{}
	for _, t := range mod.Textures {
		out["texture "+strings.ToLower(filepath.Base(t))] = true
	}
	for _, p := range mod.Patches {
		root := filepath.Join(m.modDir(mod.Name), p.Root)
		filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if path != root && strings.EqualFold(d.Name(), "riivolution") {
					return fs.SkipDir
				}
				return nil
			}
			low := strings.ToLower(d.Name())
			if strings.HasPrefix(low, "tex1_") || strings.HasPrefix(low, "readme") || strings.HasSuffix(low, ".txt") {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			out[strings.ToLower(filepath.ToSlash(rel))] = true
			return nil
		})
	}
	return out
}

func (m *Manager) conflicts(game string) []conflict {
	var names []string
	var files []map[string]bool
	out := []conflict{}
	for _, mod := range m.Mods {
		if mod.Game != game || !mod.Enabled {
			continue
		}
		mine := m.modFiles(mod)
		for i, other := range files {
			c := conflict{A: names[i], B: mod.Name}
			for f := range mine {
				if other[f] {
					c.Count++
					if c.File == "" || f < c.File {
						c.File = f
					}
				}
			}
			if c.Count > 0 {
				out = append(out, c)
			}
		}
		names, files = append(names, mod.Name), append(files, mine)
	}
	return out
}

// ---------- Diagnostic ----------

type check struct {
	OK     bool   `json:"ok"`
	Label  string `json:"label"`
	Advice string `json:"advice,omitempty"`
}

func (m *Manager) diagnose(game string) []check {
	out := []check{}
	add := func(ok bool, label, advice string) {
		if ok {
			advice = ""
		}
		out = append(out, check{ok, label, advice})
	}
	g := m.Games[game]
	if g == nil {
		return out
	}
	add(isFile(m.DolphinExe), "Moteur de jeu", "Installe le moteur avec le bouton en haut, ou choisis Dolphin.exe dans Réglages.")
	add(isFile(g.File), "Fichier du jeu", "Choisis le fichier .iso, .wbfs ou .rvz dans Réglages.")
	add(g.ID != "", "Identifiant du jeu lisible", "Utilise un .iso, .wbfs ou .rvz pour les mods de textures.")
	add(isDir(m.DolphinUserDir()), "Dossier utilisateur du moteur", "Lance une partie une fois, ou choisis le dossier dans Réglages.")
	var lost []string
	for _, mod := range m.Mods {
		if mod.Game == game && mod.Enabled && (!isDir(m.modDir(mod.Name)) || mod.ISO != "" && !isFile(mod.ISO)) {
			lost = append(lost, mod.Name)
		}
	}
	add(len(lost) == 0, "Fichiers des mods activés", "Supprime puis réinstalle : "+strings.Join(lost, ", "))
	c := m.conflicts(game)
	add(len(c) == 0, "Aucun conflit entre mods", fmt.Sprintf("%d conflit(s) : désactive un des mods concernés.", len(c)))
	add(m.Controls != nil && m.Controls.Type != "", "Manette choisie", "Ouvre Manettes et choisis Xbox, PlayStation ou clavier (facultatif si le moteur est déjà réglé).")
	return out
}

// ---------- Tournoi ----------

type TMatch struct {
	A      string `json:"a"`
	B      string `json:"b"`
	Winner string `json:"winner,omitempty"`
}

type Tournament struct {
	Rounds [][]TMatch `json:"rounds"`
}

// bye : place vide, l'adversaire passe directement au tour suivant.
const bye = "—"

func newTournament(names []string) (*Tournament, error) {
	var list []string
	for _, n := range names {
		n = strings.TrimSpace(n)
		if n == "" {
			continue
		}
		if len([]rune(n)) > 20 || n == bye || slices.ContainsFunc(list, func(x string) bool { return strings.EqualFold(x, n) }) {
			return nil, errors.New("noms différents, de 20 caractères maximum")
		}
		list = append(list, n)
	}
	if len(list) < 2 || len(list) > 16 {
		return nil, errors.New("il faut de 2 à 16 joueurs")
	}
	rand.Shuffle(len(list), func(i, j int) { list[i], list[j] = list[j], list[i] })
	size := 2
	for size < len(list) {
		size *= 2
	}
	first := make([]TMatch, size/2)
	// Les places vides sont réparties une par match.
	full := len(list) - size/2
	for i := range first {
		first[i].A, list = list[0], list[1:]
		if i < full {
			first[i].B, list = list[0], list[1:]
		} else {
			first[i].B, first[i].Winner = bye, first[i].A
		}
	}
	t := &Tournament{Rounds: [][]TMatch{first}}
	for n := size / 4; n > 0; n /= 2 {
		t.Rounds = append(t.Rounds, make([]TMatch, n))
	}
	for i, x := range first {
		if x.Winner != "" {
			t.advance(0, i)
		}
	}
	return t, nil
}

func (t *Tournament) advance(r, i int) {
	if r+1 >= len(t.Rounds) {
		return
	}
	next := &t.Rounds[r+1][i/2]
	if i%2 == 0 {
		next.A = t.Rounds[r][i].Winner
	} else {
		next.B = t.Rounds[r][i].Winner
	}
}

func (t *Tournament) win(r, i int, name string) error {
	if r < 0 || r >= len(t.Rounds) || i < 0 || i >= len(t.Rounds[r]) {
		return errors.New("match inconnu")
	}
	x := &t.Rounds[r][i]
	if x.Winner != "" || x.A == "" || x.B == "" || name != x.A && name != x.B {
		return errors.New("ce match n'est pas à jouer")
	}
	x.Winner = name
	t.advance(r, i)
	return nil
}

// ---------- Historique des matchs ----------

type Match struct {
	At       string `json:"at"`
	Player   string `json:"player"`
	Opponent string `json:"opponent"`
	Won      bool   `json:"won"`
}

// record tient à jour le score et l'historique ensemble.
func (m *Manager) record(user, what, opponent string) error {
	opponent = strings.TrimSpace(opponent)
	if len([]rune(opponent)) > 20 {
		return errors.New("nom de l'adversaire : 20 caractères maximum")
	}
	switch what {
	case "win", "loss":
		m.Matches = append(m.Matches, Match{time.Now().Format("02/01/2006 15:04"), user, opponent, what == "win"})
		if n := len(m.Matches); n > 500 {
			m.Matches = m.Matches[n-500:]
		}
	case "undo-win", "undo-loss":
		for i := len(m.Matches) - 1; i >= 0; i-- {
			if x := m.Matches[i]; strings.EqualFold(x.Player, user) && x.Won == (what == "undo-win") {
				m.Matches = slices.Delete(m.Matches, i, i+1)
				break
			}
		}
	}
	return m.AddResult(user, what)
}

// history : les matchs du joueur (le plus récent d'abord) et sa meilleure série.
func (m *Manager) history(user string) (list []Match, streak, best int) {
	list = []Match{}
	for _, x := range m.Matches {
		if !strings.EqualFold(x.Player, user) {
			continue
		}
		if x.Won {
			streak++
		} else {
			streak = 0
		}
		best = max(best, streak)
		list = append(list, x)
	}
	slices.Reverse(list)
	return
}

// ---------- Succès ----------

type achievement struct {
	Name string `json:"name"`
	Text string `json:"text"`
	Done int    `json:"done"`
	Goal int    `json:"goal"`
}

func (m *Manager) achievements(user string) []achievement {
	var p Player
	for _, x := range m.Players {
		if strings.EqualFold(x.Name, user) {
			p = *x
		}
	}
	_, _, best := m.history(user)
	list := []achievement{
		{"Premier éclair", "Gagner un 1v1", p.Wins, 1},
		{"Série électrique", "Gagner 3 matchs d’affilée", best, 3},
		{"Champion", "Gagner 25 matchs", p.Wins, 25},
		{"Échauffement", "Jouer 1 heure", int(p.Seconds / 3600), 1},
		{"Infatigable", "Jouer 10 heures", int(p.Seconds / 3600), 10},
		{"Collectionneur", "Avoir 5 mods installés", len(m.Mods), 5},
	}
	for i := range list {
		list[i].Done = min(list[i].Done, list[i].Goal)
	}
	return list
}

// ---------- Ambiance ----------

type Ambiance struct {
	Level   int  `json:"level"` // 0 calme, 1 normal, 2 orage
	Thunder bool `json:"thunder"`
}

func (m *Manager) ambiance() Ambiance {
	if m.Ambiance == nil {
		return Ambiance{Level: 1, Thunder: true}
	}
	return *m.Ambiance
}
