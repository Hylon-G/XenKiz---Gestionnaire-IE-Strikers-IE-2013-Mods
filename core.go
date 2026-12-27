// Logique du lanceur : jeux, bibliothèque de mods, textures, Riivolution, lancement.
package main

import (
	"archive/zip"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var gameKeys = []string{"s1", "s13"}

var gameNames = map[string]string{"s1": "Inazuma Eleven Strikers", "s13": "Inazuma Eleven GO Strikers 2013"}

type Game struct {
	File string `json:"file"`
	ID   string `json:"id"`
}

type Option struct {
	Section string   `json:"section"`
	ID      string   `json:"id,omitempty"`
	Name    string   `json:"name"`
	Choices []string `json:"choices"`
	Choice  int      `json:"choice"` // 0 = désactivé
}

type Patch struct {
	XML     string    `json:"xml"`  // relatif au dossier du mod
	Root    string    `json:"root"` // idem
	Targets string    `json:"targets,omitempty"`
	Options []*Option `json:"options"`
}

type Mod struct {
	Name      string   `json:"name"`
	Game      string   `json:"game"`
	Textures  []string `json:"textures,omitempty"` // fichiers tex1_* relatifs
	Patches   []*Patch `json:"patches,omitempty"`
	ISO       string   `json:"iso,omitempty"` // image de jeu déjà moddée
	Enabled   bool     `json:"enabled"`
	Installed []string `json:"installed,omitempty"`
	Roots     []string `json:"roots,omitempty"`
	// Origine GameBanana, pour signaler les nouvelles versions.
	Banana   int   `json:"banana,omitempty"`
	FileDate int64 `json:"fileDate,omitempty"`
}

type Config struct {
	Version    int               `json:"version"`
	DolphinExe string            `json:"dolphinExe"`
	UserDir    string            `json:"userDir"` // vide = détection automatique
	Games      map[string]*Game  `json:"games"`
	Mods       []*Mod            `json:"mods"`
	Graphics   *Graphics         `json:"graphics,omitempty"`
	Controls   *Controls         `json:"controls,omitempty"`
	Intro      *Intro            `json:"intro,omitempty"`
	Profiles   []*Profile        `json:"profiles,omitempty"`
	Stats      map[string]*Stat  `json:"stats,omitempty"`
	Admin      *Admin            `json:"admin,omitempty"`
	Accounts   []*Account        `json:"accounts,omitempty"`
	Players    []*Player         `json:"players,omitempty"`
	SaveOwner  map[string]string `json:"saveOwner,omitempty"` // qui a sa partie en place
	UpdateURL  string            `json:"updateUrl,omitempty"`
	Tournament *Tournament       `json:"tournament,omitempty"`
	Matches    []Match           `json:"matches,omitempty"`
	Ambiance   *Ambiance         `json:"ambiance,omitempty"`
	// Ancien champ de la version 1.
	OldDir string `json:"dolphinDir,omitempty"`
}

type Manager struct {
	Home string
	Config
}

func Load(home string) (*Manager, error) {
	m := &Manager{Home: home}
	data, err := os.ReadFile(filepath.Join(home, "config.json"))
	fresh := errors.Is(err, fs.ErrNotExist)
	if err != nil && !fresh {
		return nil, err
	}
	if !fresh {
		if err := json.Unmarshal(data, &m.Config); err != nil {
			return nil, err
		}
	}
	if m.Games == nil {
		m.Games = map[string]*Game{}
	}
	for _, k := range gameKeys {
		if m.Games[k] == nil {
			m.Games[k] = &Game{}
		}
	}
	if !fresh && m.Version < 2 {
		m.migrate()
	}
	m.Version = 2
	return m, nil
}

// migrate reprend la bibliothèque de la première version (Strikers 2013 uniquement).
func (m *Manager) migrate() {
	for _, mod := range m.Mods {
		removeInstalled(mod)
		mod.Game = "s13"
		if t, p, _, err := detect(m.modDir(mod.Name)); err == nil {
			mod.Textures, mod.Patches = t, p
		}
	}
	m.OldDir = ""
}

func (m *Manager) Save() error {
	if err := os.MkdirAll(m.Home, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(&m.Config, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(m.Home, "config.tmp")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(m.Home, "config.json"))
}

func (m *Manager) modDir(name string) string { return filepath.Join(m.Home, "mods", name) }

func (m *Manager) Find(name string) (*Mod, error) {
	for _, mod := range m.Mods {
		if mod.Name == name {
			return mod, nil
		}
	}
	return nil, errors.New("mod introuvable")
}

// ---------- Image du jeu ----------

var idRe = regexp.MustCompile(`^[A-Z0-9]{6}$`)

// DiscID lit l'identifiant à 6 caractères dans l'en-tête de l'image disque.
func DiscID(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	head := make([]byte, 4)
	if _, err := io.ReadFull(f, head); err != nil {
		return ""
	}
	var off int64
	switch string(head) {
	case "WBFS":
		off = 0x200
	case "RVZ\x01", "WIA\x01":
		off = 0x58
	case "CISO":
		off = 0x8000
	}
	id := make([]byte, 6)
	if _, err := f.ReadAt(id, off); err != nil || !idRe.Match(id) {
		return ""
	}
	return string(id)
}

// SetGame enregistre l'image d'un jeu et renvoie un avertissement éventuel.
func (m *Manager) SetGame(key, file string) (string, error) {
	g := m.Games[key]
	if g == nil {
		return "", errors.New("jeu inconnu")
	}
	switch strings.ToLower(filepath.Ext(file)) {
	case ".iso", ".wbfs", ".rvz", ".wia", ".ciso", ".gcz":
	default:
		return "", errors.New("choisissez un fichier .iso, .wbfs, .rvz, .wia, .ciso ou .gcz")
	}
	id := DiscID(file)
	if g.ID != "" && g.ID != id {
		// L'identifiant change : retirer les textures de l'ancien emplacement.
		for _, mod := range m.Mods {
			if mod.Game == key {
				removeInstalled(mod)
			}
		}
	}
	g.File, g.ID = file, id
	warn := ""
	is2013 := strings.HasPrefix(id, "S5S")
	if key == "s1" && is2013 {
		warn = "Attention : ce fichier ressemble à Strikers 2013, pas au premier Strikers."
	} else if key == "s13" && id != "" && !is2013 {
		warn = "Attention : identifiant " + id + " inattendu pour Strikers 2013 (S5S…)."
	} else if id == "" {
		warn = "Identifiant du jeu illisible : les mods de textures ne seront pas disponibles. Utilisez un .iso, .wbfs ou .rvz."
	}
	return warn, m.Save()
}

// ---------- Import ----------

func isImage(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".iso", ".wbfs", ".rvz", ".wia", ".ciso", ".gcz":
		return true
	}
	return false
}

// Une seule image moddée peut être active par jeu.
func (m *Manager) onlyImage(active *Mod) {
	for _, mod := range m.Mods {
		if mod != active && mod.Game == active.Game && mod.ISO != "" {
			mod.Enabled = false
			removeInstalled(mod)
		}
	}
}

func (m *Manager) Import(source, game string) (*Mod, string, error) {
	if m.Games[game] == nil {
		return nil, "", errors.New("jeu inconnu")
	}
	info, err := os.Stat(source)
	if err != nil {
		return nil, "", err
	}
	base := filepath.Base(source)
	image := !info.IsDir() && isImage(source)
	if !info.IsDir() {
		if !image && !strings.EqualFold(filepath.Ext(source), ".zip") {
			return nil, "", errors.New("formats acceptés : .zip, image de jeu moddée (.iso, .wbfs, .rvz) ou dossier. Pour un .rar ou un .7z, extrayez-le puis ajoutez le dossier")
		}
		base = strings.TrimSuffix(base, filepath.Ext(base))
	}
	name := m.freeName(base)
	dir := m.modDir(name)
	iso := ""
	if image {
		// L'image reste à sa place : elle est trop lourde pour être dupliquée.
		iso, _ = filepath.Abs(source)
		err = os.MkdirAll(dir, 0o755)
	} else if info.IsDir() {
		abs, _ := filepath.Abs(source)
		lib, _ := filepath.Abs(m.Home)
		if within(abs, lib) || within(lib, abs) {
			return nil, "", errors.New("ce dossier contient la bibliothèque du lanceur (ou en fait partie)")
		}
		err = copyTree(source, dir)
	} else {
		err = unzip(source, dir)
	}
	var tex []string
	var patches []*Patch
	if err == nil && !image {
		tex, patches, iso, err = detect(dir)
	}
	if err != nil {
		os.RemoveAll(dir)
		return nil, "", err
	}
	mod := &Mod{Name: name, Game: game, Textures: tex, Patches: patches, ISO: iso, Enabled: true}
	if iso != "" {
		m.onlyImage(mod)
	}
	m.Mods = append(m.Mods, mod)
	sort.Slice(m.Mods, func(i, j int) bool { return strings.ToLower(m.Mods[i].Name) < strings.ToLower(m.Mods[j].Name) })
	warn := ""
	id := m.Games[game].ID
	for _, p := range patches {
		if p.Targets != "" && id != "" && !strings.HasPrefix(id, p.Targets) {
			warn = fmt.Sprintf("Ce mod vise le jeu « %s », mais le fichier choisi est « %s ». Vérifiez que vous êtes sur le bon onglet.", p.Targets, id)
		}
	}
	return mod, warn, m.Save()
}

func (m *Manager) freeName(base string) string {
	base = strings.Trim(base, ". ")
	if base == "" {
		base = "Mod"
	}
	name := base
	for i := 2; ; i++ {
		if _, err := os.Stat(m.modDir(name)); errors.Is(err, fs.ErrNotExist) {
			return name
		}
		name = fmt.Sprintf("%s (%d)", base, i)
	}
}

type wiidisc struct {
	XMLName xml.Name `xml:"wiidisc"`
	ID      struct {
		Game string `xml:"game,attr"`
	} `xml:"id"`
	Sections []struct {
		Name    string `xml:"name,attr"`
		Options []struct {
			ID      string `xml:"id,attr"`
			Name    string `xml:"name,attr"`
			Default string `xml:"default,attr"`
			Choices []struct {
				Name string `xml:"name,attr"`
			} `xml:"choice"`
		} `xml:"option"`
	} `xml:"options>section"`
}

func parsePatch(file string) (*Patch, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var w wiidisc
	d := xml.NewDecoder(strings.NewReader(string(data)))
	d.Strict = false
	d.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
	if err := d.Decode(&w); err != nil {
		return nil, err
	}
	p := &Patch{Targets: w.ID.Game, Options: []*Option{}}
	for _, s := range w.Sections {
		for _, o := range s.Options {
			opt := &Option{Section: s.Name, ID: o.ID, Name: o.Name, Choices: []string{}}
			for _, c := range o.Choices {
				opt.Choices = append(opt.Choices, c.Name)
			}
			if len(opt.Choices) == 0 {
				continue
			}
			// Activé par défaut : le choix prévu par l'auteur, sinon le premier.
			opt.Choice, _ = strconv.Atoi(o.Default)
			if opt.Choice < 1 || opt.Choice > len(opt.Choices) {
				opt.Choice = 1
			}
			p.Options = append(p.Options, opt)
		}
	}
	return p, nil
}

// detect reconnaît les patchs Riivolution et les textures Dolphin (tex1_*).
func detect(dir string) (tex []string, patches []*Patch, iso string, err error) {
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		low := strings.ToLower(d.Name())
		if d.IsDir() {
			if p != dir && low == "riivolution" {
				entries, _ := os.ReadDir(p)
				for _, e := range entries {
					if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".xml") {
						continue
					}
					if patch, perr := parsePatch(filepath.Join(p, e.Name())); perr == nil {
						patch.XML = filepath.Join(rel, e.Name())
						patch.Root = filepath.Dir(rel)
						patches = append(patches, patch)
					}
				}
			}
		} else if isImage(low) {
			iso = p
		} else if ext := filepath.Ext(low); strings.HasPrefix(low, "tex1_") && (ext == ".png" || ext == ".dds") {
			tex = append(tex, rel)
		}
		return nil
	})
	if err == nil && len(tex) == 0 && len(patches) == 0 && iso == "" {
		err = errors.New("format non reconnu. Il faut un pack Riivolution (dossier « riivolution » avec un .xml) un pack de textures (fichiers tex1_…) ou une image de jeu moddée")
	}
	return
}

// ---------- Dossier utilisateur de Dolphin ----------

func isDir(p string) bool {
	i, err := os.Stat(p)
	return err == nil && i.IsDir()
}

func isFile(p string) bool {
	i, err := os.Stat(p)
	return err == nil && !i.IsDir()
}

func (m *Manager) DolphinUserDir() string {
	if m.UserDir != "" {
		return m.UserDir
	}
	if m.DolphinExe != "" {
		d := filepath.Dir(m.DolphinExe)
		if isFile(filepath.Join(d, "portable.txt")) {
			return filepath.Join(d, "User")
		}
	}
	// Même priorité que Dolphin : l'ancien dossier dans Documents, puis AppData.
	for _, c := range []string{
		filepath.Join(os.Getenv("USERPROFILE"), "Documents", "Dolphin Emulator"),
		filepath.Join(os.Getenv("OneDrive"), "Documents", "Dolphin Emulator"),
	} {
		if filepath.IsAbs(c) && isDir(filepath.Join(c, "Config")) {
			return c
		}
	}
	if a := os.Getenv("APPDATA"); a != "" {
		return filepath.Join(a, "Dolphin Emulator")
	}
	return ""
}

// ---------- Textures ----------

func installedOK(mod *Mod, dest string) bool {
	if len(mod.Installed) != len(mod.Textures) {
		return false
	}
	for _, f := range mod.Installed {
		if !within(f, dest) || !isFile(f) {
			return false
		}
	}
	return true
}

func (m *Manager) installTextures(mod *Mod, id string) error {
	user := m.DolphinUserDir()
	if id == "" {
		return errors.New("identifiant du jeu illisible : impossible d'installer les textures (utilisez un .iso, .wbfs ou .rvz)")
	}
	if user == "" {
		return errors.New("dossier utilisateur de Dolphin introuvable (voir Réglages)")
	}
	root := filepath.Join(user, "Load", "Textures", id)
	dest := filepath.Join(root, "smm_"+mod.Name)
	if installedOK(mod, dest) {
		return nil
	}
	if err := removeInstalled(mod); err != nil {
		return err
	}
	// Ce sous-dossier n'appartient qu'au lanceur.
	if err := os.RemoveAll(dest); err != nil {
		return err
	}
	mod.Roots = []string{root}
	for _, rel := range mod.Textures {
		to := filepath.Join(dest, rel)
		mod.Installed = append(mod.Installed, to)
		if err := copyFile(filepath.Join(m.modDir(mod.Name), rel), to); err != nil {
			removeInstalled(mod)
			return err
		}
	}
	return nil
}

func removeInstalled(mod *Mod) error {
	var first error
	var left []string
	for _, f := range mod.Installed {
		if err := os.Remove(f); err != nil && !errors.Is(err, fs.ErrNotExist) {
			left = append(left, f)
			if first == nil {
				first = err
			}
			continue
		}
		// Retire les dossiers devenus vides, sans remonter au-delà du dossier Load visé.
		for d := filepath.Dir(f); ; d = filepath.Dir(d) {
			deeper := false
			for _, r := range mod.Roots {
				if d != r && within(d, r) {
					deeper = true
				}
			}
			if !deeper || os.Remove(d) != nil {
				break
			}
		}
	}
	mod.Installed = left
	return first
}

// ---------- Activation, options, suppression ----------

func (m *Manager) Toggle(name string) error {
	mod, err := m.Find(name)
	if err != nil {
		return err
	}
	if mod.Enabled {
		if err := removeInstalled(mod); err != nil {
			return fmt.Errorf("fermez Dolphin puis réessayez : %w", err)
		}
	}
	mod.Enabled = !mod.Enabled
	if mod.Enabled && mod.ISO != "" {
		m.onlyImage(mod)
	}
	return m.Save()
}

func (m *Manager) SetOption(name string, patch, opt, choice int) error {
	mod, err := m.Find(name)
	if err != nil {
		return err
	}
	if patch < 0 || patch >= len(mod.Patches) || opt < 0 || opt >= len(mod.Patches[patch].Options) {
		return errors.New("option inconnue")
	}
	o := mod.Patches[patch].Options[opt]
	if choice < 0 || choice > len(o.Choices) {
		return errors.New("choix inconnu")
	}
	o.Choice = choice
	return m.Save()
}

func (m *Manager) Delete(name string) error {
	mod, err := m.Find(name)
	if err != nil {
		return err
	}
	if err := removeInstalled(mod); err != nil {
		return fmt.Errorf("fermez Dolphin puis réessayez : %w", err)
	}
	if err := os.RemoveAll(m.modDir(mod.Name)); err != nil {
		return err
	}
	for i, x := range m.Mods {
		if x == mod {
			m.Mods = append(m.Mods[:i], m.Mods[i+1:]...)
			break
		}
	}
	return m.Save()
}

// ---------- Lancement ----------

type descOption struct {
	Section string `json:"section-name"`
	ID      string `json:"option-id,omitempty"`
	Name    string `json:"option-name"`
	Choice  int    `json:"choice"`
}

type descPatch struct {
	XML     string       `json:"xml"`
	Root    string       `json:"root"`
	Options []descOption `json:"options"`
}

type descriptor struct {
	Type    string `json:"type"`
	Version int    `json:"version"`
	Base    string `json:"base-file"`
	Name    string `json:"display-name"`
	Riiv    struct {
		Patches []descPatch `json:"patches"`
	} `json:"riivolution"`
}

// Prepare installe ce qu'il faut et renvoie les arguments à passer à Dolphin.
func (m *Manager) Prepare(game string, withMods bool) ([]string, error) {
	g := m.Games[game]
	if g == nil {
		return nil, errors.New("jeu inconnu")
	}
	if !isFile(m.DolphinExe) {
		return nil, errors.New("indiquez d'abord où se trouve Dolphin.exe")
	}
	base, id := g.File, g.ID
	if withMods {
		for _, mod := range m.Mods {
			if mod.Game == game && mod.Enabled && mod.ISO != "" {
				base = mod.ISO
				if other := DiscID(base); other != "" {
					id = other
				}
			}
		}
	}
	if !isFile(base) {
		return nil, errors.New("fichier du jeu introuvable : choisissez-le à nouveau")
	}
	target := base
	var extra []string
	if !withMods {
		extra = []string{"-C", "Graphics.Settings.HiresTextures=False"}
	} else {
		desc := descriptor{Type: "dolphin-game-mod-descriptor", Version: 1, Base: base, Name: gameNames[game]}
		textures := false
		for _, mod := range m.Mods {
			if mod.Game != game {
				continue
			}
			if !mod.Enabled {
				if err := removeInstalled(mod); err != nil {
					return nil, err
				}
				continue
			}
			if len(mod.Textures) > 0 {
				if err := m.installTextures(mod, id); err != nil {
					return nil, err
				}
				textures = true
			}
			for _, p := range mod.Patches {
				dp := descPatch{
					XML:     filepath.Join(m.modDir(mod.Name), p.XML),
					Root:    filepath.Join(m.modDir(mod.Name), p.Root),
					Options: []descOption{},
				}
				for _, o := range p.Options {
					dp.Options = append(dp.Options, descOption{o.Section, o.ID, o.Name, o.Choice})
				}
				desc.Riiv.Patches = append(desc.Riiv.Patches, dp)
			}
		}
		if textures {
			extra = []string{"-C", "Graphics.Settings.HiresTextures=True"}
		}
		if len(desc.Riiv.Patches) > 0 {
			data, err := json.MarshalIndent(desc, "", "  ")
			if err != nil {
				return nil, err
			}
			target = filepath.Join(m.Home, "launch-"+game+".json")
			if err := os.MkdirAll(m.Home, 0o755); err != nil {
				return nil, err
			}
			if err := os.WriteFile(target, data, 0o600); err != nil {
				return nil, err
			}
		}
		if err := m.Save(); err != nil {
			return nil, err
		}
	}
	args := []string{"-b", "-e", target}
	if m.UserDir != "" {
		args = append(args, "-u", m.UserDir)
	}
	return append(args, extra...), nil
}

// ---------- Fichiers ----------

func within(p, root string) bool {
	rel, err := filepath.Rel(root, p)
	return err == nil && filepath.IsLocal(rel)
}

func copyFile(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	return writeNew(to, in)
}

func writeNew(to string, in io.Reader) error {
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(to)
	}
	return err
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		return copyFile(p, filepath.Join(dst, rel))
	})
}

func unzip(src, dst string) error {
	z, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer z.Close()
	for _, f := range z.File {
		name := filepath.FromSlash(strings.ReplaceAll(f.Name, "\\", "/"))
		if f.FileInfo().IsDir() || !f.Mode().IsRegular() {
			continue
		}
		if !filepath.IsLocal(name) {
			return fmt.Errorf("archive refusée, chemin dangereux : %s", f.Name)
		}
		to := filepath.Join(dst, name)
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		in, err := f.Open()
		if err != nil {
			return err
		}
		err = writeNew(to, in)
		in.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
