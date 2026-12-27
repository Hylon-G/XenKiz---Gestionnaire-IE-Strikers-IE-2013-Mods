// Manette du joueur 1 : Xbox, PlayStation ou clavier, avec touches modifiables.
package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type Controls struct {
	Type   string `json:"type"` // "" (inchangé), xbox, ps3, ps4, ps5, keyboard
	Index  int    `json:"index"`
	Device string `json:"device"` // nom Dolphin saisi à la main, facultatif
	// Extension choisie par jeu : classic, nunchuk, wiimote.
	Kinds map[string]string `json:"kinds"`
	// Touches modifiées : Binds["pad" ou "key"][kind][clé ini] = code.
	Binds map[string]map[string]map[string]string `json:"binds"`
}

type bind struct {
	Ini   string `json:"ini"`
	Label string `json:"label"`
	Pad   string `json:"pad"` // bouton (0-16, ordre des navigateurs) ou axe (lx-, ly+…)
	Key   string `json:"key"` // nom de touche Dolphin
}

var layouts = map[string][]bind{
	"classic": {
		{"Classic/Buttons/A", "A", "1", "L"}, {"Classic/Buttons/B", "B", "0", "K"},
		{"Classic/Buttons/X", "X", "3", "I"}, {"Classic/Buttons/Y", "Y", "2", "J"},
		{"Classic/Triggers/L", "L", "4", "U"}, {"Classic/Triggers/R", "R", "5", "O"},
		{"Classic/Buttons/ZL", "ZL", "6", "Y"}, {"Classic/Buttons/ZR", "ZR", "7", "P"},
		{"Classic/Buttons/+", "+", "9", "RETURN"}, {"Classic/Buttons/-", "−", "8", "BACK"},
		{"Classic/Buttons/Home", "Home", "16", "H"},
		{"Classic/D-Pad/Up", "Croix haut", "12", "T"}, {"Classic/D-Pad/Down", "Croix bas", "13", "G"},
		{"Classic/D-Pad/Left", "Croix gauche", "14", "F"}, {"Classic/D-Pad/Right", "Croix droite", "15", "V"},
		{"Classic/Left Stick/Up", "Stick haut", "ly+", "W"}, {"Classic/Left Stick/Down", "Stick bas", "ly-", "S"},
		{"Classic/Left Stick/Left", "Stick gauche", "lx-", "A"}, {"Classic/Left Stick/Right", "Stick droite", "lx+", "D"},
		{"Classic/Right Stick/Up", "Stick droit haut", "ry+", "UP"}, {"Classic/Right Stick/Down", "Stick droit bas", "ry-", "DOWN"},
		{"Classic/Right Stick/Left", "Stick droit gauche", "rx-", "LEFT"}, {"Classic/Right Stick/Right", "Stick droit droite", "rx+", "RIGHT"},
	},
	"nunchuk": {
		{"Buttons/A", "A", "0", "K"}, {"Buttons/B", "B", "7", "L"},
		{"Buttons/1", "1", "2", "J"}, {"Buttons/2", "2", "3", "I"},
		{"Nunchuk/Buttons/C", "C", "4", "U"}, {"Nunchuk/Buttons/Z", "Z", "6", "O"},
		{"Buttons/+", "+", "9", "RETURN"}, {"Buttons/-", "−", "8", "BACK"}, {"Buttons/Home", "Home", "16", "H"},
		{"D-Pad/Up", "Croix haut", "12", "T"}, {"D-Pad/Down", "Croix bas", "13", "G"},
		{"D-Pad/Left", "Croix gauche", "14", "F"}, {"D-Pad/Right", "Croix droite", "15", "V"},
		{"Nunchuk/Stick/Up", "Stick haut", "ly+", "W"}, {"Nunchuk/Stick/Down", "Stick bas", "ly-", "S"},
		{"Nunchuk/Stick/Left", "Stick gauche", "lx-", "A"}, {"Nunchuk/Stick/Right", "Stick droite", "lx+", "D"},
		{"IR/Up", "Pointeur haut", "ry+", "UP"}, {"IR/Down", "Pointeur bas", "ry-", "DOWN"},
		{"IR/Left", "Pointeur gauche", "rx-", "LEFT"}, {"IR/Right", "Pointeur droite", "rx+", "RIGHT"},
		{"Shake/X", "Secouer", "5", "SPACE"},
	},
	"wiimote": {
		{"Buttons/A", "A", "2", "L"}, {"Buttons/B", "B", "7", "I"},
		{"Buttons/1", "1", "0", "J"}, {"Buttons/2", "2", "1", "K"},
		{"Buttons/+", "+", "9", "RETURN"}, {"Buttons/-", "−", "8", "BACK"}, {"Buttons/Home", "Home", "16", "H"},
		{"D-Pad/Up", "Croix haut", "12", "W"}, {"D-Pad/Down", "Croix bas", "13", "S"},
		{"D-Pad/Left", "Croix gauche", "14", "A"}, {"D-Pad/Right", "Croix droite", "15", "D"},
		{"Shake/X", "Secouer", "5", "SPACE"},
	},
}

// Noms Dolphin : identiques en XInput et en SDL (SDL accepte « Button A » par position).
var padNames = []string{"Button A", "Button B", "Button X", "Button Y", "Shoulder L", "Shoulder R",
	"Trigger L", "Trigger R", "Back", "Start", "Thumb L", "Thumb R", "Pad N", "Pad S", "Pad W", "Pad E", "Guide"}

var sdlNames = map[string]string{"ps3": "PS3 Controller", "ps4": "PS4 Controller", "ps5": "DualSense Wireless Controller"}

var (
	keyRe    = regexp.MustCompile(`^[A-Z0-9]{1,16}$`)
	deviceRe = regexp.MustCompile(`^(SDL|XInput|DInput)/[0-9]/[^\x00-\x1f]{1,80}$`)
)

func padName(code string) string {
	if n, err := strconv.Atoi(code); err == nil {
		if n >= 0 && n < len(padNames) {
			return padNames[n]
		}
		return ""
	}
	if len(code) == 3 && strings.ContainsRune("lr", rune(code[0])) && strings.ContainsRune("xy", rune(code[1])) &&
		strings.ContainsRune("+-", rune(code[2])) {
		side := map[byte]string{'l': "Left", 'r': "Right"}[code[0]]
		return side + " " + strings.ToUpper(code[1:2]) + code[2:]
	}
	return ""
}

func (c *Controls) kind(game string) string {
	if k := c.Kinds[game]; layouts[k] != nil {
		return k
	}
	if game == "s13" {
		return "classic"
	}
	return "nunchuk"
}

func (c *Controls) check() error {
	switch c.Type {
	case "", "xbox", "ps3", "ps4", "ps5", "keyboard":
	default:
		return errors.New("type de manette inconnu")
	}
	if c.Index < 0 || c.Index > 3 || (c.Device != "" && !deviceRe.MatchString(c.Device)) {
		return errors.New("nom de manette invalide (exemple : SDL/0/PS4 Controller)")
	}
	for mode, kinds := range c.Binds {
		for _, m := range kinds {
			for _, v := range m {
				if (mode == "key" && !keyRe.MatchString(v)) || (mode == "pad" && padName(v) == "") {
					return errors.New("touche non prise en charge")
				}
			}
		}
	}
	return nil
}

// lines construit la section Wiimote1 de WiimoteNew.ini.
func (c *Controls) lines(game string) []string {
	kind, mode := c.kind(game), "pad"
	device := "XInput/" + strconv.Itoa(c.Index) + "/Gamepad"
	if n := sdlNames[c.Type]; n != "" {
		device = "SDL/" + strconv.Itoa(c.Index) + "/" + n
	}
	if c.Type == "keyboard" {
		mode, device = "key", "DInput/0/Keyboard Mouse"
	} else if c.Device != "" {
		device = c.Device
	}
	out := []string{"Device = " + device, "Source = 1"}
	switch kind {
	case "classic":
		out = append(out, "Extension = Classic")
	case "nunchuk":
		out = append(out, "Extension = Nunchuk")
	case "wiimote":
		out = append(out, "Options/Sideways Wiimote = True")
	}
	for _, b := range layouts[kind] {
		code := b.Pad
		if mode == "key" {
			code = b.Key
		}
		if v := c.Binds[mode][kind][b.Ini]; v != "" {
			code = v
		}
		name := code
		if mode == "pad" {
			name = padName(code)
		}
		line := b.Ini + " = `" + name + "`"
		out = append(out, line)
		// Les gâchettes et la secousse ont plusieurs entrées pour une même touche.
		switch b.Ini {
		case "Classic/Triggers/L", "Classic/Triggers/R":
			out = append(out, line[:len("Classic/Triggers/L")]+"-Analog = `"+name+"`")
		case "Shake/X":
			out = append(out, "Shake/Y = `"+name+"`", "Shake/Z = `"+name+"`")
		}
	}
	return out
}

func (m *Manager) originalPad() string { return filepath.Join(m.Home, "wiimote1-original.json") }

// applyControls écrit la manette du joueur 1, en gardant une copie des réglages d'origine.
// Avec le type vide, les réglages d'origine sont remis.
func (m *Manager) applyControls(game string) error {
	c := m.Controls
	saved, err := os.ReadFile(m.originalPad())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if (c == nil || c.Type == "") && saved == nil {
		return nil
	}
	user := m.DolphinUserDir()
	if user == "" {
		return errors.New("dossier utilisateur de Dolphin introuvable (voir Réglages)")
	}
	path := filepath.Join(user, "Config", "WiimoteNew.ini")
	if c == nil || c.Type == "" {
		var b iniBackup
		if err := json.Unmarshal(saved, &b); err != nil {
			return err
		}
		lines := b.Lines
		if !b.Present {
			lines = nil
		} else if lines == nil {
			lines = []string{}
		}
		if _, err := swapSection(b.Path, b.Section, lines); err != nil {
			return err
		}
		return os.Remove(m.originalPad())
	}
	if saved == nil {
		b := iniBackup{Path: path, Section: "Wiimote1"}
		if b.Lines, b.Present, err = readSection(path, b.Section); err != nil {
			return err
		}
		data, err := json.Marshal(b)
		if err != nil {
			return err
		}
		if err := os.WriteFile(m.originalPad(), data, 0o600); err != nil {
			return err
		}
	}
	_, err = swapSection(path, "Wiimote1", c.lines(game))
	return err
}
