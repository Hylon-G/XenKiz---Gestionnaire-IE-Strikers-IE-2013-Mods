// Mode admin : réservé au propriétaire, installe des codes Gecko dans Dolphin.
package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type Admin struct {
	Codes []string `json:"codes,omitempty"` // codes activés
}

// Préfixe qui distingue nos codes de ceux ajoutés par le joueur.
const prefix = "$XA "

// cheatsOn indique si un code actif concerne l'image choisie pour ce jeu.
func (m *Manager) cheatsOn(game string) bool {
	g := m.Games[game]
	return g != nil && m.Admin != nil && slices.ContainsFunc(codes, func(c Code) bool {
		return c.Disc == g.ID && slices.Contains(m.Admin.Codes, c.ID)
	})
}

// SetCodes écrit la sélection dans les réglages par jeu de Dolphin.
func (m *Manager) SetCodes(on []string) error {
	dir := m.DolphinUserDir()
	if dir == "" {
		return errors.New("dossier utilisateur de Dolphin introuvable (voir Réglages)")
	}
	var kept []string
	games := []string{}
	for _, c := range codes {
		if slices.Contains(on, c.ID) {
			kept = append(kept, c.ID)
		}
		if !slices.Contains(games, c.Disc) {
			games = append(games, c.Disc)
		}
	}
	for _, g := range games {
		var sel []Code
		for _, c := range codes {
			if c.Disc == g && slices.Contains(kept, c.ID) {
				sel = append(sel, c)
			}
		}
		p := filepath.Join(dir, "GameSettings", g+".ini")
		lines, err := readLines(p)
		if err != nil {
			return err
		}
		if lines == nil && len(sel) == 0 {
			continue
		}
		lines = setSection(lines, "Gecko", func(b []string) []string {
			b = stripOurs(b)
			for _, c := range sel {
				b = append(b, prefix+c.Title)
				b = append(b, c.Lines...)
			}
			return b
		})
		lines = setSection(lines, "Gecko_Enabled", func(b []string) []string {
			b = slices.DeleteFunc(b, func(l string) bool { return strings.HasPrefix(l, prefix) })
			for _, c := range sel {
				b = append(b, prefix+c.Title)
			}
			return b
		})
		if len(sel) > 0 {
			if err := m.backupSave(dir, g); err != nil {
				return fmt.Errorf("copie de ta partie impossible, rien n'a été activé pour %s : %w", g, err)
			}
		}
		if err := writeLines(p, lines); err != nil {
			return err
		}
	}
	if m.Admin == nil {
		m.Admin = &Admin{}
	}
	m.Admin.Codes = kept
	return m.Save()
}

// backupSave copie la sauvegarde Wii du jeu avant d'activer des codes.
func (m *Manager) backupSave(dir, id string) error {
	src := filepath.Join(dir, "Wii", "title", "00010000", hex.EncodeToString([]byte(id[:4])), "data")
	if !isDir(src) {
		return nil
	}
	root := filepath.Join(m.Home, "sauvegardes")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	// Un dossier neuf à chaque fois, même pour deux copies au même instant.
	dst, err := os.MkdirTemp(root, id+"-"+time.Now().Format("20060102-150405")+"-")
	if err != nil {
		return err
	}
	return os.CopyFS(dst, os.DirFS(src))
}

func readLines(p string) ([]string, error) {
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimRight(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n"), "\n"), nil
}

func writeLines(p string, l []string) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(strings.TrimLeft(strings.Join(l, "\n"), "\n")+"\n"), 0o644)
}

// setSection remplace le contenu d'une section ini par le résultat de f.
func setSection(lines []string, name string, f func([]string) []string) []string {
	start := slices.IndexFunc(lines, func(l string) bool { return strings.EqualFold(strings.TrimSpace(l), "["+name+"]") })
	if start < 0 {
		lines = append(lines, "["+name+"]")
		start = len(lines) - 1
	}
	end := start + 1
	for end < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[end]), "[") {
		end++
	}
	body := f(slices.Clone(lines[start+1 : end]))
	return slices.Concat(lines[:start+1], body, lines[end:])
}

// stripOurs retire nos codes (titre et lignes) sans toucher aux autres.
func stripOurs(body []string) (out []string) {
	ours := false
	for _, l := range body {
		if strings.HasPrefix(l, "$") {
			ours = strings.HasPrefix(l, prefix)
		}
		if !ours {
			out = append(out, l)
		}
	}
	return
}
