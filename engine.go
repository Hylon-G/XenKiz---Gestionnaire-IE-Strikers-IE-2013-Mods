// Installation automatique du moteur d'émulation (Dolphin officiel, en mode portable).
package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const engineVersion = "2612"

var (
	engineURL = "https://dl.dolphin-emu.org/releases/" + engineVersion + "/dolphin-" + engineVersion + "-x64.7z"
	// 7zr : l'extracteur officiel de 7-Zip, nécessaire pour ouvrir l'archive.
	sevenZipURL = "https://github.com/ip7z/7zip/releases/download/26.06/7zr.exe"
	extract     = func(tool, archive, dir string) error {
		cmd := exec.Command(tool, "x", "-y", "-o"+dir, archive)
		hideWindow(cmd)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("extraction impossible : %v %s", err, out)
		}
		return nil
	}
)

type engineStatus struct {
	Busy  bool   `json:"busy"`
	Step  string `json:"step"`
	Error string `json:"error"`
}

func (s *server) setStatus(st engineStatus) { s.engine.Store(&st) }

func (s *server) status() engineStatus {
	if p := s.engine.Load(); p != nil {
		return *p
	}
	return engineStatus{}
}

// startInstall lance l'installation en arrière-plan.
func (s *server) startInstall() {
	if s.status().Busy {
		return
	}
	s.setStatus(engineStatus{Busy: true, Step: "Préparation…"})
	home := s.m.Home
	go func() {
		exe, err := installEngine(home, func(step string) { s.setStatus(engineStatus{Busy: true, Step: step}) })
		if err == nil {
			s.mu.Lock()
			s.m.DolphinExe, s.m.UserDir = exe, ""
			err = s.m.Save()
			s.mu.Unlock()
		}
		st := engineStatus{}
		if err != nil {
			st.Error = err.Error()
		}
		s.setStatus(st)
	}()
}

type counter struct {
	done, total int64
	last        time.Time
	report      func(done, total int64)
}

func (c *counter) Write(p []byte) (int, error) {
	c.done += int64(len(p))
	if time.Since(c.last) > 300*time.Millisecond {
		c.last = time.Now()
		c.report(c.done, c.total)
	}
	return len(p), nil
}

func fetchFile(url, to string, report func(done, total int64)) error {
	client := http.Client{Timeout: 20 * time.Minute}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Xenkiz/"+appVersion)
	res, err := client.Do(req)
	if err != nil {
		return errors.New("téléchargement impossible (connexion ?) : " + err.Error())
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errors.New("téléchargement refusé : " + res.Status)
	}
	f, err := os.Create(to)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, io.TeeReader(res.Body, &counter{total: res.ContentLength, report: report}))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

func installEngine(home string, step func(string)) (string, error) {
	final := filepath.Join(home, "engine")
	if exe := findExe(final); exe != "" {
		return exe, nil
	}
	tmp := filepath.Join(home, "engine.tmp")
	if err := os.RemoveAll(tmp); err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	out := filepath.Join(tmp, "out")
	if err := os.MkdirAll(out, 0o755); err != nil {
		return "", err
	}
	progress := func(name string) func(int64, int64) {
		return func(done, total int64) {
			if total > 0 {
				step(fmt.Sprintf("%s : %d %%", name, done*100/total))
			}
		}
	}
	tool, archive := filepath.Join(tmp, "7zr.exe"), filepath.Join(tmp, "dolphin.7z")
	step("Téléchargement de l’extracteur…")
	if err := fetchFile(sevenZipURL, tool, progress("Extracteur")); err != nil {
		return "", err
	}
	step("Téléchargement du moteur…")
	if err := fetchFile(engineURL, archive, progress("Moteur")); err != nil {
		return "", err
	}
	step("Installation…")
	if err := extract(tool, archive, out); err != nil {
		return "", err
	}
	exe := findExe(out)
	if exe == "" {
		return "", errors.New("Dolphin.exe absent de l'archive")
	}
	dir := filepath.Dir(exe)
	// Mode portable : réglages et sauvegardes restent dans le dossier du lanceur.
	if err := os.WriteFile(filepath.Join(dir, "portable.txt"), nil, 0o644); err != nil {
		return "", err
	}
	cfg := filepath.Join(dir, "User", "Config")
	if err := os.MkdirAll(cfg, 0o755); err != nil {
		return "", err
	}
	ini := "[Analytics]\nEnabled = False\nPermissionAsked = True\n[Interface]\nConfirmStop = False\n"
	if err := os.WriteFile(filepath.Join(cfg, "Dolphin.ini"), []byte(ini), 0o644); err != nil {
		return "", err
	}
	rel, err := filepath.Rel(out, exe)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", errors.New("archive inattendue")
	}
	// Ne remplace jamais un dossier existant : il peut contenir des sauvegardes.
	if _, err := os.Stat(final); err == nil {
		return "", errors.New("le dossier « engine » existe déjà sans Dolphin.exe : renommez-le puis réessayez")
	}
	if err := os.Rename(out, final); err != nil {
		return "", err
	}
	return filepath.Join(final, rel), nil
}

func findExe(dir string) string {
	found := ""
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.EqualFold(d.Name(), "Dolphin.exe") {
			found = p
			return fs.SkipAll
		}
		return nil
	})
	return found
}
