package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestMedia(t *testing.T) {
	s := &server{m: &Manager{Home: t.TempDir()}, host: "example.com"}
	get := func(slot string) int {
		w := httptest.NewRecorder()
		s.handler().ServeHTTP(w, httptest.NewRequest("GET", "/media/"+slot, nil))
		return w.Code
	}
	if get("img-s1") != 200 || get("img-s13") != 200 || get("musique") != 302 || get("config.json") != 404 {
		t.Fatal("réponses par défaut")
	}
	if get("son-s1") != 200 || get("son-s13") != 200 {
		t.Fatal("son intégré")
	}
	src := filepath.Join(t.TempDir(), "a.MP3")
	os.WriteFile(src, []byte("x"), 0o600)
	if err := s.setMedia("son-s13", src); err != nil {
		t.Fatal(err)
	}
	if get("son-s13") != 200 || get("son-s1") != 200 {
		t.Fatal("son partagé")
	}
	if s.setMedia("img-s1", src) == nil {
		t.Fatal("un son ne doit pas servir d'image")
	}
}
