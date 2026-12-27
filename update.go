// Mises à jour : Xenkiz n'installe qu'un programme signé par la clé du propriétaire.
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Adresse du fichier update.json publié avec chaque version.
var updateURL = "https://github.com/Hylon-G/XenKiz---Gestionnaire-IE-Strikers-IE-2013-Mods/releases/latest/download/update.json"

var updateKey = "e0aaec34d094cc92ebbe14796b3c04eb4aa3490a39cd3b29fa06da4854cdba23"

// Repère lu par l'outil de publication.
const versionMarker = "XENKIZ-VERSION:" + appVersion + ":"

type manifest struct {
	Version string `json:"version"`
	File    string `json:"file"`
	SHA256  string `json:"sha256"`
	Sig     string `json:"signature"`
	// Affichage seulement, non couvert par la signature.
	Notes []string `json:"notes,omitempty"`
}

// report suit l'avancement ; total vaut 0 quand la taille est inconnue.
type report func(step string, done, total int64)

type progressReader struct {
	r           io.Reader
	done, total int64
	on          report
}

func (c *progressReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.done += int64(n)
	c.on("download", c.done, c.total)
	return n, err
}

var updateClient = &http.Client{
	Timeout: 3 * time.Minute,
	CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if r.URL.Scheme != "https" || len(via) > 5 {
			return errors.New("redirection refusée")
		}
		return nil
	},
}

func fetchUpdate(link string, limit int64, on ...report) ([]byte, error) {
	if !strings.HasPrefix(link, "https://") {
		return nil, errors.New("l'adresse doit commencer par https://")
	}
	res, err := updateClient.Get(link)
	if err != nil {
		return nil, errors.New("serveur de mise à jour injoignable")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("serveur de mise à jour : erreur %d", res.StatusCode)
	}
	var body io.Reader = res.Body
	if len(on) > 0 {
		body = &progressReader{r: body, total: max(res.ContentLength, 0), on: on[0]}
	}
	b, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err == nil && int64(len(b)) > limit {
		err = errors.New("fichier trop gros")
	}
	return b, err
}

func newer(a, b string) bool {
	var a1, a2, b1, b2 int
	fmt.Sscanf(a, "%d.%d", &a1, &a2)
	fmt.Sscanf(b, "%d.%d", &b1, &b2)
	return a1 > b1 || a1 == b1 && a2 > b2
}

// checkUpdate renvoie la mise à jour disponible, ou nil.
func checkUpdate(link string) (*manifest, error) {
	b, err := fetchUpdate(link, 1<<16)
	if err != nil {
		return nil, err
	}
	var m manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, errors.New("update.json illisible")
	}
	key, _ := hex.DecodeString(updateKey)
	sig, _ := hex.DecodeString(m.Sig)
	if len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, []byte(m.Version+"\n"+m.SHA256), sig) {
		return nil, errors.New("signature invalide : mise à jour refusée")
	}
	if !newer(m.Version, appVersion) {
		return nil, nil
	}
	return &m, nil
}

// applyUpdate télécharge, vérifie puis remplace le programme.
func applyUpdate(link, exe string, on ...report) (string, error) {
	step := report(func(string, int64, int64) {})
	if len(on) > 0 {
		step = on[0]
	}
	step("check", 0, 0)
	m, err := checkUpdate(link)
	if err != nil {
		return "", err
	}
	if m == nil {
		return "Xenkiz est déjà à jour.", nil
	}
	base, err := url.Parse(link)
	if err != nil {
		return "", err
	}
	file, err := base.Parse(m.File)
	if err != nil {
		return "", err
	}
	step("download", 0, 0)
	data, err := fetchUpdate(file.String(), 100<<20, step)
	if err != nil {
		return "", err
	}
	step("verify", 0, 0)
	if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != m.SHA256 {
		return "", errors.New("fichier abîmé : mise à jour refusée")
	}
	step("install", 0, 0)
	if err := os.WriteFile(exe+".new", data, 0o755); err != nil {
		return "", err
	}
	// Windows permet de renommer un programme en cours, pas de l'écraser.
	os.Remove(exe + ".old")
	if err := os.Rename(exe, exe+".old"); err != nil {
		return "", err
	}
	if err := os.Rename(exe+".new", exe); err != nil {
		os.Rename(exe+".old", exe)
		return "", err
	}
	return "Version " + m.Version + " installée. Relance Xenkiz pour l'utiliser.", nil
}
