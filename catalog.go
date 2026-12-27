// Catalogue GameBanana et installation d'un mod en un clic.
package main

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

var (
	gbAPI = "https://gamebanana.com/apiv11"
	// Jeux sur GameBanana : GO Strikers 2013, et Strikers 2012 Xtreme (onglet Strikers).
	gbGames = map[string]int{"s13": 15421, "s1": 24334}
	httpsOK = func(u *url.URL) bool { return u.Scheme == "https" }
)

type catalogMod struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Author string `json:"author"`
	Img    string `json:"img"`
}

type remoteFile struct {
	Name string `json:"name" `
	Size int64  `json:"size"`
	URL  string `json:"url"`
	MD5  string `json:"-"`
	date int64
}

func get(address string) (*http.Response, error) {
	req, err := http.NewRequest("GET", address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Xenkiz/"+appVersion)
	client := http.Client{Timeout: 2 * time.Hour}
	res, err := client.Do(req)
	if err != nil {
		return nil, errors.New("téléchargement impossible (connexion ?) : " + err.Error())
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, errors.New("le serveur a refusé : " + res.Status)
	}
	return res, nil
}

func getJSON(address string, out any) error {
	res, err := get(address)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if err := json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(out); err != nil {
		return errors.New("réponse illisible de GameBanana")
	}
	return nil
}

// catalog liste tous les mods d'un jeu, page après page.
func catalog(game string) ([]catalogMod, error) {
	id := gbGames[game]
	if id == 0 {
		return nil, errors.New("jeu inconnu")
	}
	list := []catalogMod{}
	seen := map[int]bool{}
	for page := 1; page <= 40; page++ {
		var r struct {
			Meta struct {
				Complete bool `json:"_bIsComplete"`
			} `json:"_aMetadata"`
			Records []struct {
				ID        int    `json:"_idRow"`
				Name      string `json:"_sName"`
				Submitter struct {
					Name string `json:"_sName"`
				} `json:"_aSubmitter"`
				Media struct {
					Images []struct {
						Base  string `json:"_sBaseUrl"`
						File  string `json:"_sFile"`
						Small string `json:"_sFile220"`
					} `json:"_aImages"`
				} `json:"_aPreviewMedia"`
			} `json:"_aRecords"`
		}
		address := fmt.Sprintf("%s/Mod/Index?_nPage=%d&_nPerpage=50&_aFilters%%5BGeneric_Game%%5D=%d", gbAPI, page, id)
		if err := getJSON(address, &r); err != nil {
			return nil, err
		}
		added := 0
		for _, m := range r.Records {
			if seen[m.ID] {
				continue
			}
			seen[m.ID] = true
			added++
			c := catalogMod{ID: m.ID, Name: m.Name, Author: m.Submitter.Name}
			if len(m.Media.Images) > 0 {
				i := m.Media.Images[0]
				if i.Small != "" {
					c.Img = i.Base + "/" + i.Small
				} else if i.File != "" {
					c.Img = i.Base + "/" + i.File
				}
			}
			list = append(list, c)
		}
		if r.Meta.Complete || added == 0 {
			break
		}
	}
	return list, nil
}

// gbFiles liste les fichiers d'un mod, le plus récent d'abord.
func gbFiles(id int) ([]remoteFile, error) {
	var r struct {
		Files []struct {
			Name string `json:"_sFile"`
			Size int64  `json:"_nFilesize"`
			URL  string `json:"_sDownloadUrl"`
			MD5  string `json:"_sMd5Checksum"`
			Date int64  `json:"_tsDateAdded"`
		} `json:"_aFiles"`
	}
	if err := getJSON(fmt.Sprintf("%s/Mod/%d/DownloadPage", gbAPI, id), &r); err != nil {
		return nil, err
	}
	var files []remoteFile
	for _, f := range r.Files {
		files = append(files, remoteFile{f.Name, f.Size, f.URL, f.MD5, f.Date})
	}
	if len(files) == 0 {
		return nil, errors.New("ce mod ne propose aucun fichier sur GameBanana")
	}
	sort.SliceStable(files, func(i, j int) bool { return files[i].date > files[j].date })
	return files, nil
}

var (
	driveRe     = regexp.MustCompile(`/file/d/([\w-]+)`)
	mediafireRe = regexp.MustCompile(`href="(https://download[^"]*mediafire\.com/[^"]+)"`)
	gbModRe     = regexp.MustCompile(`^/(?:mods|dl)/(\d+)$`)
)

// resolve transforme un lien de partage en lien de téléchargement direct.
func resolve(address string) (string, error) {
	u, err := url.Parse(address)
	if err != nil || !httpsOK(u) {
		return "", errors.New("lien refusé")
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	switch {
	case host == "drive.google.com":
		id := u.Query().Get("id")
		if m := driveRe.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
		}
		if id == "" {
			return "", errors.New("lien Google Drive vers un dossier : ouvre-le dans le navigateur")
		}
		return "https://drive.usercontent.google.com/download?export=download&confirm=t&id=" + url.QueryEscape(id), nil
	case host == "dropbox.com":
		q := u.Query()
		q.Set("dl", "1")
		u.RawQuery = q.Encode()
		return u.String(), nil
	case host == "pixeldrain.com" && strings.HasPrefix(u.Path, "/u/"):
		return "https://pixeldrain.com/api/file/" + strings.TrimPrefix(u.Path, "/u/"), nil
	case host == "mediafire.com":
		res, err := get(address)
		if err != nil {
			return "", err
		}
		defer res.Body.Close()
		page, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
		if m := mediafireRe.FindSubmatch(page); m != nil {
			return html.UnescapeString(string(m[1])), nil
		}
		return "", errors.New("lien MediaFire introuvable")
	case host == "mega.nz" || host == "mega.co.nz" || host == "1fichier.com":
		return "", errors.New(host + " ne permet pas le téléchargement direct : utilise « Ouvrir dans le navigateur »")
	case host == "github.com" && !strings.Contains(u.Path, "/releases/download/") && !strings.Contains(u.Path, "/archive/"):
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) < 2 {
			return "", errors.New("lien GitHub incomplet")
		}
		var r struct {
			Assets []struct {
				Name string `json:"name"`
				URL  string `json:"browser_download_url"`
			} `json:"assets"`
		}
		if getJSON("https://api.github.com/repos/"+url.PathEscape(parts[0])+"/"+url.PathEscape(parts[1])+"/releases/latest", &r) == nil {
			for _, a := range r.Assets {
				if ext := strings.ToLower(path.Ext(a.Name)); ext == ".zip" || ext == ".7z" || ext == ".rar" {
					return a.URL, nil
				}
			}
		}
		return "https://github.com/" + parts[0] + "/" + parts[1] + "/archive/HEAD.zip", nil
	}
	return address, nil
}

// kindOf reconnaît le format d'après les premiers octets.
func kindOf(head []byte) string {
	switch {
	case bytes.HasPrefix(head, []byte("PK\x03\x04")):
		return ".zip"
	case bytes.HasPrefix(head, []byte("7z\xbc\xaf\x27\x1c")):
		return ".7z"
	case bytes.HasPrefix(head, []byte("Rar!")):
		return ".rar"
	case bytes.HasPrefix(head, []byte("RVZ\x01")):
		return ".rvz"
	case bytes.HasPrefix(head, []byte("WBFS")):
		return ".wbfs"
	case len(head) >= 28 && bytes.Equal(head[24:28], []byte{0x5D, 0x1C, 0x9E, 0xA3}):
		return ".iso"
	}
	return ""
}

var badChars = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]+`)

// fetchMod télécharge un fichier et renvoie le chemin à importer (archive zip, image ou dossier).
func fetchMod(home, tmp, address, title, sum string, step func(string)) (string, error) {
	res, err := get(address)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if title == "" {
		if _, p, err := mime.ParseMediaType(res.Header.Get("Content-Disposition")); err == nil {
			title = p["filename"]
		}
		if title == "" {
			title = path.Base(res.Request.URL.Path)
		}
		title = strings.TrimSuffix(title, path.Ext(title))
	}
	title = strings.Trim(badChars.ReplaceAllString(title, " "), " .")
	if len([]rune(title)) > 60 {
		title = strings.TrimSpace(string([]rune(title)[:60]))
	}
	if title == "" {
		title = "Mod"
	}
	raw := filepath.Join(tmp, "download")
	f, err := os.Create(raw)
	if err != nil {
		return "", err
	}
	hash := md5.New()
	count := &counter{total: res.ContentLength, report: func(done, total int64) {
		text := fmt.Sprintf("Téléchargement : %d Mo", done>>20)
		if total > 0 {
			text += fmt.Sprintf(" sur %d", total>>20)
		}
		step(text)
	}}
	_, err = io.Copy(io.MultiWriter(f, hash, count), res.Body)
	f.Close()
	if err != nil {
		return "", errors.New("téléchargement interrompu : " + err.Error())
	}
	if sum != "" && !strings.EqualFold(sum, hex.EncodeToString(hash.Sum(nil))) {
		return "", errors.New("fichier abîmé pendant le téléchargement : réessaie")
	}
	head := make([]byte, 32)
	in, err := os.Open(raw)
	if err != nil {
		return "", err
	}
	n, _ := io.ReadFull(in, head)
	in.Close()
	switch kind := kindOf(head[:n]); kind {
	case ".zip":
		to := filepath.Join(tmp, title+kind)
		return to, os.Rename(raw, to)
	case ".7z", ".rar":
		step("Extraction…")
		out := filepath.Join(tmp, title)
		if err := os.MkdirAll(out, 0o755); err != nil {
			return "", err
		}
		return out, unpack(home, kind, raw, out)
	case ".iso", ".wbfs", ".rvz":
		// L'image moddée est trop lourde pour être copiée : on la garde à part.
		dir := filepath.Join(home, "images")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
		to := filepath.Join(dir, title+kind)
		for i := 2; isFile(to); i++ {
			to = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", title, i, kind))
		}
		return to, os.Rename(raw, to)
	}
	return "", errors.New("ce lien ne donne pas un mod (page web ou format inconnu) : utilise « Ouvrir dans le navigateur »")
}

// unpack ouvre un .7z avec 7zr, ou un .rar avec l'outil tar de Windows.
func unpack(home, kind, archive, out string) error {
	if kind == ".rar" {
		cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "tar.exe"), "-xf", archive, "-C", out)
		hideWindow(cmd)
		if err := cmd.Run(); err != nil {
			return errors.New("ce .rar ne peut pas être ouvert par Windows : extrais-le à la main puis « Ajouter un dossier »")
		}
		return nil
	}
	tool := filepath.Join(home, "tools", "7zr.exe")
	if !isFile(tool) {
		if err := os.MkdirAll(filepath.Dir(tool), 0o755); err != nil {
			return err
		}
		if err := fetchFile(sevenZipURL, tool+".tmp", func(int64, int64) {}); err != nil {
			return err
		}
		if err := os.Rename(tool+".tmp", tool); err != nil {
			return err
		}
	}
	return extract(tool, archive, out)
}

// origin : fiche GameBanana du mod, et ancien mod à remplacer lors d'une mise à jour.
type origin struct {
	banana  int
	replace string
}

// startModInstall télécharge puis installe en arrière-plan.
func (s *server) startModInstall(game, address, title, sum string, from ...origin) error {
	if s.m.Games[game] == nil {
		return errors.New("jeu inconnu")
	}
	if s.job().Busy {
		return errors.New("un mod est déjà en cours d'installation")
	}
	s.modJob.Store(&engineStatus{Busy: true, Step: "Connexion…"})
	home := s.m.Home
	go func() {
		st := engineStatus{}
		defer func() { s.modJob.Store(&st) }()
		step := func(t string) { s.modJob.Store(&engineStatus{Busy: true, Step: t}) }
		tmp, err := os.MkdirTemp("", "smm-mod")
		if err == nil {
			defer os.RemoveAll(tmp)
			var direct, file string
			if direct, err = resolve(address); err == nil {
				file, err = fetchMod(home, tmp, direct, title, sum, step)
			}
			if err == nil {
				step("Installation…")
				s.mu.Lock()
				var mod *Mod
				var warn string
				mod, warn, err = s.m.Import(file, game)
				if err == nil && len(from) > 0 {
					err = s.m.track(mod, from[0])
				}
				s.mu.Unlock()
				if err == nil {
					st.Step = "« " + mod.Name + " » installé et activé. " + warn
				}
			}
		}
		if err != nil {
			st.Error = err.Error()
		}
	}()
	return nil
}

func (s *server) job() engineStatus {
	if p := s.modJob.Load(); p != nil {
		return *p
	}
	return engineStatus{}
}

var gbLink = func(address string) int {
	u, err := url.Parse(address)
	if err != nil || strings.TrimPrefix(u.Hostname(), "www.") != "gamebanana.com" {
		return 0
	}
	id := 0
	if m := gbModRe.FindStringSubmatch(u.Path); m != nil && strings.HasPrefix(u.Path, "/mods/") {
		fmt.Sscan(m[1], &id)
	}
	return id
}

// track mémorise l'origine du mod et désactive la version qu'il remplace.
func (m *Manager) track(mod *Mod, from origin) error {
	if from.banana > 0 {
		mod.Banana, mod.FileDate = from.banana, time.Now().Unix()
	}
	if old, err := m.Find(from.replace); err == nil && old != mod && old.Enabled {
		if err := m.Toggle(old.Name); err != nil {
			return err
		}
	}
	return m.Save()
}
