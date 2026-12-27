// Publier : double-clic (avec Xenkiz.exe à côté) ou glisser Xenkiz.exe dessus
// pour créer update.json. La clé xenkiz-cle-privee.txt doit être à côté de ce programme.
package main

import (
	"bufio"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func publish(exe, keyFile string) (string, error) {
	seed, err := os.ReadFile(keyFile)
	if err != nil {
		return "", errors.New("clé introuvable : place xenkiz-cle-privee.txt à côté de ce programme")
	}
	raw, err := hex.DecodeString(strings.TrimSpace(string(seed)))
	if err != nil || len(raw) != ed25519.SeedSize {
		return "", errors.New("clé illisible")
	}
	data, err := os.ReadFile(exe)
	if err != nil {
		return "", err
	}
	v := regexp.MustCompile(`XENKIZ-VERSION:(\d+\.\d+):`).FindSubmatch(data)
	if v == nil {
		return "", errors.New("ce fichier n'est pas un Xenkiz avec mises à jour")
	}
	private := ed25519.NewKeyFromSeed(raw)
	// Une autre clé donnerait un update.json que Xenkiz refuserait.
	if !bytes.Contains(data, []byte(hex.EncodeToString(private.Public().(ed25519.PublicKey)))) {
		return "", errors.New("cette clé ne correspond pas à ce Xenkiz.exe")
	}
	sum := sha256.Sum256(data)
	version, hash := string(v[1]), hex.EncodeToString(sum[:])
	sig := ed25519.Sign(private, []byte(version+"\n"+hash))
	out, _ := json.MarshalIndent(map[string]any{"version": version, "file": "Xenkiz.exe", "sha256": hash, "signature": hex.EncodeToString(sig), "notes": notes(data, version)}, "", "  ")
	return version, os.WriteFile(filepath.Join(filepath.Dir(exe), "update.json"), out, 0o644)
}

// notes relit les nouveautés de la version, embarquées dans Xenkiz.exe.
func notes(data []byte, version string) []string {
	block := regexp.MustCompile(`(?s)#XENKIZ-NOTES\r?\n(.*?)#XENKIZ-FIN`).FindSubmatch(data)
	out := []string{}
	if block == nil {
		return out
	}
	current := false
	for _, l := range strings.Split(string(block[1]), "\n") {
		l = strings.TrimSpace(l)
		if v, ok := strings.CutPrefix(l, "## "); ok {
			current = v == version
		} else if item, ok := strings.CutPrefix(l, "- "); ok && current {
			out = append(out, item)
		}
	}
	return out
}

func main() {
	self, _ := os.Executable()
	dir := filepath.Dir(self)
	// Sans fichier glissé, on prend le Xenkiz.exe posé à côté.
	exe := filepath.Join(dir, "Xenkiz.exe")
	if len(os.Args) == 2 {
		exe = os.Args[1]
	}
	v, err := publish(exe, filepath.Join(dir, "xenkiz-cle-privee.txt"))
	// La clé peut aussi être dans le dossier courant (publication automatique).
	if _, missing := os.Stat(filepath.Join(dir, "xenkiz-cle-privee.txt")); missing != nil {
		v, err = publish(exe, "xenkiz-cle-privee.txt")
	}
	if err != nil {
		fmt.Println("Erreur :", err)
	} else {
		fmt.Println("update.json créé pour la version", v, ": mets-le en ligne avec Xenkiz.exe.")
	}
	fmt.Println("Appuie sur Entrée pour fermer.")
	bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		os.Exit(1)
	}
}
