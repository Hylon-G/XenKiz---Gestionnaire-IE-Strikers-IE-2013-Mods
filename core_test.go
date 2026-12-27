package main

import (
	"archive/zip"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const testXML = `<wiidisc version="1"><id game="S5S"/><options><section name="Mod"><option name="Pack" default="0"><choice name="Actif"><patch id="a"/></choice></option></section></options><patch id="a"><folder external="/mod" disc="/"/></patch></wiidisc>`

func makeZip(t *testing.T, path string, files map[string]string) {
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	for n, c := range files {
		e, _ := w.Create(n)
		e.Write([]byte(c))
	}
	w.Close()
	f.Close()
}

func write(t *testing.T, p, c string) {
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(c), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLaunch(t *testing.T) {
	tmp := t.TempDir()
	m, _ := Load(filepath.Join(tmp, "home"))
	m.UserDir = filepath.Join(tmp, "user")
	m.DolphinExe = filepath.Join(tmp, "Dolphin.exe")
	write(t, m.DolphinExe, "x")
	iso := filepath.Join(tmp, "go.iso")
	write(t, iso, "S5SJHF"+strings.Repeat("\x00", 100))
	if w, err := m.SetGame("s13", iso); err != nil || w != "" || m.Games["s13"].ID != "S5SJHF" {
		t.Fatal(w, err)
	}
	rvz := filepath.Join(tmp, "a.rvz")
	write(t, rvz, "RVZ\x01"+strings.Repeat("\x00", 0x54)+"STQJHF")
	if DiscID(rvz) != "STQJHF" {
		t.Fatal("rvz")
	}

	z := filepath.Join(tmp, "Pack.zip")
	makeZip(t, z, map[string]string{"P/riivolution/m.xml": testXML, "P/mod/dat.bin": "d", "tex/tex1_a.png": "p"})
	mod, warn, err := m.Import(z, "s13")
	if err != nil || warn != "" || len(mod.Textures) != 1 || len(mod.Patches) != 1 || mod.Patches[0].Options[0].Choice != 1 {
		t.Fatal(err, warn, mod)
	}
	args, err := m.Prepare("s13", true)
	if err != nil || !slices.Contains(args, "Graphics.Settings.HiresTextures=True") || filepath.Ext(args[2]) != ".json" {
		t.Fatal(args, err)
	}
	var d descriptor
	data, _ := os.ReadFile(args[2])
	if json.Unmarshal(data, &d) != nil || d.Base != iso || !isFile(d.Riiv.Patches[0].XML) || !isFile(filepath.Join(d.Riiv.Patches[0].Root, "mod", "dat.bin")) {
		t.Fatal(string(data))
	}
	t.Log(string(data))
	texFile := filepath.Join(m.UserDir, "Load", "Textures", "S5SJHF", "smm_Pack", "tex", "tex1_a.png")
	if !isFile(texFile) {
		t.Fatal("texture absente")
	}
	// Sans mod : image d'origine, textures coupées.
	args, err = m.Prepare("s13", false)
	if err != nil || args[2] != iso || !slices.Contains(args, "Graphics.Settings.HiresTextures=False") {
		t.Fatal(args, err)
	}
	// Second lancement avec mods : réinstallation inutile mais valide.
	if _, err := m.Prepare("s13", true); err != nil {
		t.Fatal(err)
	}
	if err := m.Toggle("Pack"); err != nil || isFile(texFile) {
		t.Fatal("désactivation", err)
	}
	if args, _ := m.Prepare("s13", true); args[2] != iso {
		t.Fatal("mod désactivé encore appliqué")
	}
	if err := m.Delete("Pack"); err != nil || isDir(m.modDir("Pack")) {
		t.Fatal(err)
	}
	bad := filepath.Join(tmp, "Bad.zip")
	makeZip(t, bad, map[string]string{"../evil.txt": "x"})
	if _, _, err := m.Import(bad, "s1"); err == nil || isFile(filepath.Join(m.Home, "mods", "evil.txt")) {
		t.Fatal("zip dangereux accepté")
	}
}

func TestMigrationAndSecurity(t *testing.T) {
	home := t.TempDir()
	old := filepath.Join(home, "dolphin", "Load", "Riivolution", "mod", "dat.bin")
	write(t, old, "d")
	write(t, filepath.Join(home, "mods", "Vieux", "riivolution", "m.xml"), testXML)
	cfg, _ := json.Marshal(map[string]any{"dolphinDir": filepath.Join(home, "dolphin"), "mods": []any{map[string]any{
		"name": "Vieux", "enabled": true, "installed": []string{old}, "roots": []string{filepath.Join(home, "dolphin", "Load", "Riivolution")}}}})
	write(t, filepath.Join(home, "config.json"), string(cfg))
	m, err := Load(home)
	if err != nil || isFile(old) || m.Mods[0].Game != "s13" || len(m.Mods[0].Patches) != 1 {
		t.Fatal("migration", err)
	}
	s := &server{m: m, token: "secret", host: "127.0.0.1:1"}
	for _, c := range []struct {
		host, token string
		want        int
	}{{"127.0.0.1:1", "secret", 200}, {"127.0.0.1:1", "", 403}, {"evil.example:1", "secret", 403}} {
		r := httptest.NewRequest("GET", "/api/state", nil)
		r.Host = c.host
		r.Header.Set("X-Token", c.token)
		w := httptest.NewRecorder()
		s.handler().ServeHTTP(w, r)
		if w.Code != c.want {
			t.Fatal(c, w.Code)
		}
	}
}

func TestImageMods(t *testing.T) {
	tmp := t.TempDir()
	m, _ := Load(filepath.Join(tmp, "home"))
	m.DolphinExe = filepath.Join(tmp, "Dolphin.exe")
	write(t, m.DolphinExe, "x")
	orig := filepath.Join(tmp, "orig.iso")
	write(t, orig, "S5SJHF")
	m.SetGame("s13", orig)
	a, b := filepath.Join(tmp, "FR.iso"), filepath.Join(tmp, "ES.iso")
	write(t, a, "S5SJHF")
	write(t, b, "S5SJHF")
	m.Import(a, "s13")
	if _, _, err := m.Import(b, "s13"); err != nil {
		t.Fatal(err)
	}
	if with, _ := m.Prepare("s13", true); with[2] != b {
		t.Fatal(with)
	}
	if without, _ := m.Prepare("s13", false); without[2] != orig {
		t.Fatal(without)
	}
	m.Toggle("FR")
	if with, _ := m.Prepare("s13", true); with[2] != a {
		t.Fatal(with)
	}
	if err := m.Delete("FR"); err != nil || !isFile(a) {
		t.Fatal("l'image d'origine ne doit pas être supprimée", err)
	}
	for _, n := range []string{"", "..", "../x.zip", "a/b.zip"} {
		if _, err := downloadPath(n); err == nil {
			t.Fatal("chemin accepté", n)
		}
	}
}
