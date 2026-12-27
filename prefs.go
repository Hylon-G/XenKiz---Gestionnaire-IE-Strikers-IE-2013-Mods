// Préférences : graphismes, intro, profils de mods et temps de jeu.
package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

const appVersion = "2.1"

type Graphics struct {
	Custom     bool   `json:"custom"` // faux : on ne touche pas aux réglages de Dolphin
	Resolution int    `json:"resolution"`
	Fullscreen bool   `json:"fullscreen"`
	VSync      bool   `json:"vsync"`
	FPS        bool   `json:"fps"`
	Aspect     int    `json:"aspect"`
	MSAA       int    `json:"msaa"`
	Aniso      int    `json:"aniso"`
	Backend    string `json:"backend"`
}

type Intro struct {
	Start  bool   `json:"start"`
	Games  string `json:"games"` // always, change, never
	Volume int    `json:"volume"`
}

type Profile struct {
	Name string   `json:"name"`
	Game string   `json:"game"`
	Mods []string `json:"mods"`
}

type Stat struct {
	Seconds int64  `json:"seconds"`
	Last    string `json:"last"`
}

func defaultIntro() *Intro { return &Intro{Start: true, Games: "always", Volume: 80} }

func (g *Graphics) check() error {
	if !slices.Contains([]int{1, 2, 3, 4, 6}, g.Resolution) || g.Aspect < 0 || g.Aspect > 3 ||
		!slices.Contains([]int{1, 2, 4, 8}, g.MSAA) || g.Aniso < 0 || g.Aniso > 4 ||
		!slices.Contains([]string{"", "D3D", "D3D12", "Vulkan", "OGL"}, g.Backend) {
		return errors.New("réglage graphique inconnu")
	}
	return nil
}

// args : réglages passés à Dolphin au lancement, sans modifier ses fichiers.
func (g *Graphics) args() []string {
	if g == nil || !g.Custom {
		return nil
	}
	b := map[bool]string{true: "True", false: "False"}
	set := []string{
		fmt.Sprintf("Graphics.Settings.InternalResolution=%d", g.Resolution),
		"Dolphin.Display.Fullscreen=" + b[g.Fullscreen],
		"Graphics.Hardware.VSync=" + b[g.VSync],
		"Graphics.Settings.ShowFPS=" + b[g.FPS],
		fmt.Sprintf("Graphics.Settings.AspectRatio=%d", g.Aspect),
		fmt.Sprintf("Graphics.Settings.MSAA=%d", g.MSAA),
		fmt.Sprintf("Graphics.Enhancements.MaxAnisotropy=%d", g.Aniso),
	}
	if g.Backend != "" {
		set = append(set, "Dolphin.Core.GFXBackend="+g.Backend)
	}
	var out []string
	for _, s := range set {
		out = append(out, "-C", s)
	}
	return out
}

// launchArgs prépare le jeu, la manette du joueur 1 et les graphismes.
func (m *Manager) launchArgs(game string, mods bool) ([]string, error) {
	args, err := m.Prepare(game, mods)
	if err != nil {
		return nil, err
	}
	if err := m.applyControls(game); err != nil {
		return nil, err
	}
	return append(args, m.Graphics.args()...), nil
}

func (m *Manager) addPlayTime(game string, start time.Time) {
	if m.Stats == nil {
		m.Stats = map[string]*Stat{}
	}
	if m.Stats[game] == nil {
		m.Stats[game] = &Stat{}
	}
	m.Stats[game].Seconds += int64(time.Since(start).Seconds())
	m.Stats[game].Last = start.Format("02/01/2006 15:04")
	m.Save()
}

// SaveProfile mémorise les mods activés d'un jeu sous un nom.
func (m *Manager) SaveProfile(game, name string) error {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 60 || gameNames[game] == "" {
		return errors.New("donne un nom au profil")
	}
	p := &Profile{Name: name, Game: game, Mods: []string{}}
	for _, mod := range m.Mods {
		if mod.Game == game && mod.Enabled {
			p.Mods = append(p.Mods, mod.Name)
		}
	}
	m.removeProfile(game, name)
	m.Profiles = append(m.Profiles, p)
	return m.Save()
}

func (m *Manager) removeProfile(game, name string) {
	m.Profiles = slices.DeleteFunc(m.Profiles, func(p *Profile) bool { return p.Game == game && p.Name == name })
}

func (m *Manager) ApplyProfile(game, name string) error {
	for _, p := range m.Profiles {
		if p.Game != game || p.Name != name {
			continue
		}
		// D'abord désactiver, puis activer : deux images moddées s'excluent.
		for _, on := range []bool{false, true} {
			for _, mod := range m.Mods {
				if mod.Game == game && mod.Enabled != on && slices.Contains(p.Mods, mod.Name) == on {
					if err := m.Toggle(mod.Name); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}
	return errors.New("profil introuvable")
}
