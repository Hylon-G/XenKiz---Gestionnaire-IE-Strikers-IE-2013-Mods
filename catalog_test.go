package main

import (
	"archive/zip"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestCatalogAndInstall(t *testing.T) {
	var base string
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/Mod/Index"):
			w.Write([]byte(`{"_aMetadata":{"_bIsComplete":true},"_aRecords":[{"_idRow":7,"_sName":"Test","_aSubmitter":{"_sName":"moi"}}]}`))
		case strings.HasSuffix(r.URL.Path, "/DownloadPage"):
			w.Write([]byte(`{"_aFiles":[{"_sFile":"m.zip","_sDownloadUrl":"` + base + `/m.zip","_tsDateAdded":1}]}`))
		case r.URL.Path == "/page":
			w.Write([]byte("<html>non</html>"))
		default:
			z := zip.NewWriter(w)
			f, _ := z.Create("tex1_a.png")
			f.Write([]byte("x"))
			z.Close()
		}
	}))
	defer web.Close()
	base = web.URL
	oldAPI, oldOK := gbAPI, httpsOK
	defer func() { gbAPI, httpsOK = oldAPI, oldOK }()
	gbAPI, httpsOK = base, func(*url.URL) bool { return true }

	list, err := catalog("s13")
	if err != nil || len(list) != 1 || list[0].Author != "moi" {
		t.Fatal(list, err)
	}
	files, err := gbFiles(7)
	if err != nil {
		t.Fatal(err)
	}
	s := &server{m: &Manager{Home: t.TempDir()}}
	s.m.Games = map[string]*Game{"s13": {}}
	install := func(address string) engineStatus {
		if err := s.startModInstall("s13", address, "Mon: mod", ""); err != nil {
			t.Fatal(err)
		}
		for i := 0; s.job().Busy && i < 200; i++ {
			time.Sleep(20 * time.Millisecond)
		}
		return s.job()
	}
	if st := install(files[0].URL); st.Error != "" || len(s.m.Mods) != 1 || s.m.Mods[0].Name != "Mon  mod" {
		t.Fatalf("%+v %+v", st, s.m.Mods)
	}
	if st := install(base + "/page"); st.Error == "" {
		t.Fatal("une page web n'est pas un mod")
	}
	if d, _ := resolve("https://drive.google.com/file/d/abc_1/view"); !strings.HasSuffix(d, "id=abc_1") {
		t.Fatal(d)
	}
	if gbLink("https://gamebanana.com/mods/470441") != 470441 {
		t.Fatal("lien GameBanana")
	}
}
