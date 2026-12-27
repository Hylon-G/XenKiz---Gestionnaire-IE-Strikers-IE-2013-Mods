// Boutique : pages du site inazuma-eleven.fr et dossier Téléchargements.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

var site = "https://www.inazuma-eleven.fr/mods/"

var slugRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,120}$`)

var headlessMu sync.Mutex

// render charge une page avec Edge/Chrome invisible pour que son JavaScript s'exécute.
func render(profile, address string) (string, error) {
	exe := browserExe()
	if exe == "" {
		return "", errors.New("Edge ou Chrome est nécessaire pour la boutique")
	}
	headlessMu.Lock()
	defer headlessMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	args := []string{"--headless=new", "--disable-gpu", "--no-first-run", "--user-data-dir=" + profile,
		"--virtual-time-budget=15000", "--dump-dom"}
	out, err := exec.CommandContext(ctx, exe, append(append(args, browserArgs...), address)...).Output()
	if len(out) == 0 {
		if err == nil {
			err = errors.New("page vide")
		}
		return "", errors.New("impossible de charger le site (connexion ?) : " + err.Error())
	}
	return string(out), nil
}

func (s *server) page(w http.ResponseWriter, q request) {
	address := ""
	switch {
	case q.Slug != "" && slugRe.MatchString(q.Slug):
		address = site + "mod.html?slug=" + q.Slug
	case q.Slug == "" && gameNames[q.Game] != "":
		address = site + "search.html?game=" + url.QueryEscape(gameNames[q.Game])
	}
	out := map[string]string{"url": address}
	if address == "" {
		out["error"] = "page inconnue"
	} else if html, err := render(filepath.Join(s.m.Home, "headless"), address); err != nil {
		out["error"] = err.Error()
	} else {
		out["html"] = html
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

type download struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	at   time.Time
}

func downloadsDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Downloads")
}

// recentDownloads liste les archives et images téléchargées depuis 24 h.
func recentDownloads() []download {
	list := []download{}
	entries, _ := os.ReadDir(downloadsDir())
	for _, e := range entries {
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if e.IsDir() || !(ext == ".zip" || ext == ".rar" || ext == ".7z" || isImage(e.Name())) {
			continue
		}
		if i, err := e.Info(); err == nil && time.Since(i.ModTime()) < 24*time.Hour {
			list = append(list, download{e.Name(), i.Size(), i.ModTime()})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].at.After(list[j].at) })
	if len(list) > 6 {
		list = list[:6]
	}
	return list
}

func downloadPath(name string) (string, error) {
	if name == "" || name != filepath.Base(name) || !filepath.IsLocal(name) {
		return "", errors.New("fichier inconnu")
	}
	return filepath.Join(downloadsDir(), name), nil
}
