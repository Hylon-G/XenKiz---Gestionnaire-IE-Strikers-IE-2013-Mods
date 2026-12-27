package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestControls(t *testing.T) {
	home := t.TempDir()
	m := &Manager{Home: home}
	m.UserDir = filepath.Join(home, "user")
	ini := filepath.Join(m.UserDir, "Config", "WiimoteNew.ini")
	os.MkdirAll(filepath.Dir(ini), 0o755)
	original := "[Wiimote1]\nDevice = origine\n[Wiimote2]\nSource = 0\n"
	os.WriteFile(ini, []byte(original), 0o644)
	m.Controls = &Controls{Type: "ps5", Binds: map[string]map[string]map[string]string{"pad": {"classic": {"Classic/Buttons/A": "0"}}}}
	if err := m.Controls.check(); err != nil {
		t.Fatal(err)
	}
	if err := m.applyControls("s13"); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(ini)
	for _, want := range []string{"SDL/0/DualSense Wireless Controller", "Classic/Buttons/A = `Button A`",
		"Classic/Left Stick/Up = `Left Y+`", "Classic/Triggers/L-Analog = `Shoulder L`", "[Wiimote2]"} {
		if !strings.Contains(string(got), want) {
			t.Fatal("manque " + want + "\n" + string(got))
		}
	}
	m.Controls.Type = "keyboard"
	m.applyControls("s1")
	got, _ = os.ReadFile(ini)
	if !strings.Contains(string(got), "Nunchuk/Stick/Up = `W`") || !strings.Contains(string(got), "Shake/Z = `SPACE`") {
		t.Fatal(string(got))
	}
	m.Controls.Type = ""
	if err := m.applyControls("s1"); err != nil {
		t.Fatal(err)
	}
	if got, _ = os.ReadFile(ini); !strings.Contains(string(got), "Device = origine") || strings.Contains(string(got), "Keyboard") {
		t.Fatal("réglages d'origine perdus : " + string(got))
	}
	bad := &Controls{Type: "keyboard", Binds: map[string]map[string]map[string]string{"key": {"classic": {"x": "A`\n"}}}}
	if bad.check() == nil || (&Controls{Device: "SDL/0/x\n[y]"}).check() == nil {
		t.Fatal("injection acceptée")
	}
}

func TestProfilesAndGraphics(t *testing.T) {
	m := &Manager{Home: t.TempDir()}
	m.Mods = []*Mod{{Name: "a", Game: "s13", Enabled: true}, {Name: "b", Game: "s13"}}
	if err := m.SaveProfile("s13", "fr"); err != nil {
		t.Fatal(err)
	}
	m.Toggle("a")
	m.Toggle("b")
	if err := m.ApplyProfile("s13", "fr"); err != nil || !m.Mods[0].Enabled || m.Mods[1].Enabled {
		t.Fatal("profil non appliqué", err)
	}
	if (*Graphics)(nil).args() != nil {
		t.Fatal("aucun réglage attendu")
	}
	g := &Graphics{Custom: true, Resolution: 3, MSAA: 1}
	if g.check() != nil || !strings.Contains(strings.Join(g.args(), " "), "-C Graphics.Settings.InternalResolution=3") {
		t.Fatal("graphismes")
	}
}

func TestEngineInstall(t *testing.T) {
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("x")) }))
	defer web.Close()
	oldA, oldB, oldX := engineURL, sevenZipURL, extract
	defer func() { engineURL, sevenZipURL, extract = oldA, oldB, oldX }()
	engineURL, sevenZipURL = web.URL, web.URL
	extract = func(_, _, dir string) error {
		os.MkdirAll(filepath.Join(dir, "Dolphin-x64"), 0o755)
		return os.WriteFile(filepath.Join(dir, "Dolphin-x64", "Dolphin.exe"), nil, 0o755)
	}
	home := t.TempDir()
	exe, err := installEngine(home, func(string) {})
	if err != nil || !isFile(exe) {
		t.Fatal(exe, err)
	}
	m := &Manager{Home: home}
	m.DolphinExe = exe
	if m.DolphinUserDir() != filepath.Join(filepath.Dir(exe), "User") {
		t.Fatal("mode portable")
	}
}
