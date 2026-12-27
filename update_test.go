package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpdate(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	oldKey, oldClient := updateKey, updateClient
	defer func() { updateKey, updateClient = oldKey, oldClient }()
	updateKey = hex.EncodeToString(pub)
	data := []byte("nouveau programme")
	sum := sha256.Sum256(data)
	man := manifest{Version: "9.0", File: "Xenkiz.exe", SHA256: hex.EncodeToString(sum[:])}
	sign := func() { man.Sig = hex.EncodeToString(ed25519.Sign(priv, []byte(man.Version+"\n"+man.SHA256))) }
	sign()
	served := data
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/update.json" {
			json.NewEncoder(w).Encode(man)
		} else {
			w.Write(served)
		}
	}))
	defer srv.Close()
	updateClient = srv.Client()
	exe := filepath.Join(t.TempDir(), "Xenkiz.exe")
	os.WriteFile(exe, []byte("ancien"), 0o755)
	read := func() string { b, _ := os.ReadFile(exe); return string(b) }

	served = []byte("piraté")
	if _, err := applyUpdate(srv.URL+"/update.json", exe); err == nil || read() != "ancien" {
		t.Fatal("fichier modifié accepté")
	}
	served = data
	man.Version = "9.1" // signature d'une autre version
	if _, err := applyUpdate(srv.URL+"/update.json", exe); err == nil {
		t.Fatal("signature fausse acceptée")
	}
	man.Version = "1.0"
	sign()
	if m, err := checkUpdate(srv.URL + "/update.json"); err != nil || m != nil {
		t.Fatal("retour en arrière proposé")
	}
	man.Version = "9.0"
	sign()
	var steps []string
	var got int64
	on := func(step string, done, total int64) {
		if len(steps) == 0 || steps[len(steps)-1] != step {
			steps = append(steps, step)
		}
		got = max(got, done)
	}
	if _, err := applyUpdate(srv.URL+"/update.json", exe, on); err != nil || read() != string(data) {
		t.Fatal(err)
	}
	if strings.Join(steps, " ") != "check download verify install" || got != int64(len(data)) {
		t.Fatal("avancement faux", steps, got)
	}
}
