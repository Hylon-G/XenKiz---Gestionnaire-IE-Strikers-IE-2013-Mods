// Fichiers des intros choisis par le joueur (images, sons, musique).
package main

import (
	"bytes"
	"embed"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Images et son des jeux fournis avec le lanceur (remplaçables dans Réglages).
//
//go:embed art
var art embed.FS

// Musique d'ouverture lue en ligne : Otto Halmen, « Airship Thunderchild » (CC BY 3.0).
const musicURL = "https://archive.org/download/auboutdufil-archives/482/OttoHalmn-OttosCreativeCommonsTracks-01AirshipThunderchild.mp3"

var (
	imageExts = []string{".png", ".jpg", ".jpeg", ".webp"}
	soundExts = []string{".mp3", ".wav", ".ogg", ".m4a"}
)

// mediaExts donne les formats acceptés pour un emplacement, ou nil s'il n'existe pas.
func mediaExts(slot string) []string {
	switch slot {
	case "img-s1", "img-s13":
		return imageExts
	case "son-s1", "son-s13", "musique":
		return soundExts
	}
	return nil
}

func (s *server) mediaFile(slot string) string {
	for _, ext := range mediaExts(slot) {
		if p := filepath.Join(s.m.Home, "intro", slot+ext); isFile(p) {
			return p
		}
	}
	return ""
}

// setMedia copie le fichier choisi dans le dossier du lanceur.
func (s *server) setMedia(slot, src string) error {
	ext := strings.ToLower(filepath.Ext(src))
	if !slices.Contains(mediaExts(slot), ext) {
		return errors.New("format non pris en charge (images : png, jpg, webp ; sons : mp3, wav, ogg, m4a)")
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	data, err := io.ReadAll(io.LimitReader(in, 40<<20))
	if err != nil {
		return err
	}
	dir := filepath.Join(s.m.Home, "intro")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, old := range mediaExts(slot) {
		os.Remove(filepath.Join(dir, slot+old))
	}
	return os.WriteFile(filepath.Join(dir, slot+ext), data, 0o644)
}

func (s *server) media(w http.ResponseWriter, r *http.Request) {
	slot := r.PathValue("slot")
	p := s.mediaFile(slot)
	// Un seul son choisi : il sert pour les deux jeux.
	if p == "" && slot == "son-s1" {
		p = s.mediaFile("son-s13")
	} else if p == "" && slot == "son-s13" {
		p = s.mediaFile("son-s1")
	}
	w.Header().Set("Cache-Control", "no-store")
	switch {
	case p != "":
		http.ServeFile(w, r, p)
	case slot == "musique":
		http.Redirect(w, r, musicURL, http.StatusFound)
	default:
		name := slot
		if strings.HasPrefix(slot, "son-") {
			name = "son"
			w.Header().Set("Content-Type", "audio/mpeg")
		}
		data, err := art.ReadFile("art/" + name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		// Le type d’une image est reconnu d’après son contenu.
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	}
}
