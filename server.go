// Serveur local (127.0.0.1) qui affiche l'interface et exécute les actions.
package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed ui.html
var page []byte

//go:embed online.js
var onlineJS []byte

//go:embed intro.js
var introJS []byte

//go:embed extra.js
var extraJS []byte

//go:embed admin.js
var adminJS []byte

//go:embed auth.js
var authJS []byte

//go:embed profile.js
var profileJS []byte

//go:embed maj.js
var majJS []byte

//go:embed plus.js
var plusJS []byte

// Service public de mise en relation (PeerJS) et serveur STUN pour le 1v1 en ligne.
var (
	signalURL = "wss://0.peerjs.com/peerjs"
	stunURL   = "stun:stun.l.google.com:19302"
)

type server struct {
	mu      sync.Mutex
	upd     sync.Mutex // une seule mise à jour à la fois
	prog    atomic.Pointer[updateProgress]
	ready   atomic.Bool // mise à jour installée, en attente du redémarrage
	m       *Manager
	home    string
	token   string
	host    string
	clients atomic.Int32
	seen    atomic.Int64
	// Partie en ligne en cours (hôte).
	pad     atomic.Pointer[dsu]
	playing bool // Dolphin lancé avec le joueur 2 distant
	engine  atomic.Pointer[engineStatus]
	modJob  atomic.Pointer[engineStatus]
	running bool   // partie locale en cours
	admin   bool   // compte propriétaire connecté
	user    string // pseudo connecté, vide sinon
}

type request struct {
	What   string `json:"what"`
	Game   string `json:"game"`
	Name   string `json:"name"`
	Mods   bool   `json:"mods"`
	Patch  int    `json:"patch"`
	Opt    int    `json:"opt"`
	Choice int    `json:"choice"`
	Slug   string `json:"slug"`
	URL    string `json:"url"`
	File   string `json:"file"`
	Kind   string `json:"kind"`
	ID     int    `json:"id"`
	Title  string `json:"title"`

	Password string   `json:"password"`
	Confirm  string   `json:"confirm"`
	Accept   bool     `json:"accept"`
	Codes    []string `json:"codes"`

	Names    []string `json:"names"`
	Round    int      `json:"round"`
	Index    int      `json:"index"`
	Opponent string   `json:"opponent"`
	Level    int      `json:"level"`
	Thunder  bool     `json:"thunder"`
	Replace  string   `json:"replace"`

	Graphics *Graphics `json:"graphics"`
	Controls *Controls `json:"controls"`
	Intro    *Intro    `json:"intro"`
}

func (s *server) state() map[string]any {
	games := map[string]any{}
	for _, k := range gameKeys {
		g := s.m.Games[k]
		games[k] = map[string]any{"title": gameNames[k], "file": g.File, "id": g.ID, "ok": isFile(g.File)}
	}
	mods := s.m.Mods
	if mods == nil {
		mods = []*Mod{}
	}
	intro := s.m.Intro
	if intro == nil {
		intro = defaultIntro()
	}
	matches, streak, best := s.m.history(s.user)
	return map[string]any{
		"tournament": s.m.Tournament, "matches": matches, "streak": streak, "best": best,
		"achievements": s.m.achievements(s.user), "ambiance": s.m.ambiance(),
		"admin": s.adminState(), "user": s.user, "players": s.players(), "updateURL": s.updateLink(),
		"job": s.job(), "version": strings.Split(versionMarker, ":")[1], "engine": s.status(), "layouts": layouts, "intro": intro,
		"graphics": s.m.Graphics, "controls": s.m.Controls, "profiles": s.m.Profiles, "stats": s.m.Stats,
		"dolphin": s.m.DolphinExe, "dolphinOk": isFile(s.m.DolphinExe),
		"userDir": s.m.DolphinUserDir(), "userDirForced": s.m.UserDir != "",
		"games": games, "mods": mods,
		"signal": signalURL, "stun": stunURL, "online": s.playing, "running": s.running,
	}
}

// reply renvoie toujours l'état à jour, avec l'erreur ou le message éventuel.
func (s *server) reply(w http.ResponseWriter, msg string, err error) {
	out := s.state()
	if err != nil {
		out["error"] = err.Error()
	} else if msg != "" {
		out["message"] = msg
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(page)
	})
	mux.HandleFunc("GET /online.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(onlineJS)
	})
	mux.HandleFunc("GET /intro.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(introJS)
	})
	mux.HandleFunc("GET /media/{slot}", s.media)
	mux.HandleFunc("GET /extra.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(extraJS)
	})
	mux.HandleFunc("GET /admin.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(adminJS)
	})
	mux.HandleFunc("GET /auth.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(authJS)
	})
	mux.HandleFunc("GET /maj.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(majJS)
	})
	mux.HandleFunc("GET /plus.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(plusJS)
	})
	mux.HandleFunc("GET /profile.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(profileJS)
	})
	// Commandes de l'invité : ne prend pas le verrou général, pour rester rapide.
	mux.HandleFunc("POST /api/pad", func(w http.ResponseWriter, r *http.Request) {
		var p PadState
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<10)).Decode(&p); err != nil {
			http.Error(w, "requête invalide", http.StatusBadRequest)
			return
		}
		if d := s.pad.Load(); d != nil {
			d.Set(p)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /api/ping", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "smm") })
	// Tant que la fenêtre est ouverte, cette connexion reste active.
	mux.HandleFunc("GET /api/alive", func(w http.ResponseWriter, r *http.Request) {
		s.clients.Add(1)
		defer func() {
			s.seen.Store(time.Now().UnixNano())
			s.clients.Add(-1)
		}()
		w.Header().Set("Content-Type", "text/event-stream")
		f, _ := w.(http.Flusher)
		for {
			if _, err := io.WriteString(w, ": ok\n\n"); err != nil {
				return
			}
			f.Flush()
			select {
			case <-r.Context().Done():
				return
			case <-time.After(2 * time.Second):
			}
		}
	})
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.reply(w, "", nil)
	})
	mux.HandleFunc("POST /api/{action}", s.action)
	mux.HandleFunc("PUT /api/upload", s.upload)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Refuse les autres sites web : bon hôte et jeton secret obligatoires.
		if r.Host != s.host {
			http.Error(w, "refusé", http.StatusForbidden)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			t := r.Header.Get("X-Token")
			if t == "" {
				t = r.URL.Query().Get("t")
			}
			if t != s.token {
				http.Error(w, "refusé", http.StatusForbidden)
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}

func (s *server) action(w http.ResponseWriter, r *http.Request) {
	var q request
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&q); err != nil {
		http.Error(w, "requête invalide", http.StatusBadRequest)
		return
	}
	// Sans compte connecté, seules la connexion et l'inscription sont possibles.
	if s.auth(w, r.PathValue("action"), q) {
		return
	}
	// La fenêtre de choix s'ouvre sans bloquer le reste.
	picked := ""
	action := r.PathValue("action")
	switch action {
	case "update-check", "update-apply":
		s.update(w, action == "update-apply")
		return
	case "update-progress": // lu pendant le téléchargement
		p := s.prog.Load()
		if p == nil {
			p = &updateProgress{}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(p)
		return
	case "update-restart":
		s.restart(w)
		return
	case "tools":
		s.tools(w, q)
		return
	case "mod-updates":
		s.modUpdates(w, q)
		return
	case "page": // boutique : peut durer, donc sans bloquer le reste
		s.page(w, q)
		return
	case "catalog": // peut durer : sans bloquer le reste
		out := map[string]any{}
		if list, err := catalog(q.Game); err != nil {
			out["error"] = err.Error()
		} else {
			out["mods"] = list
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
		return
	case "files":
		out := map[string]any{}
		id := q.ID
		if id == 0 {
			id = gbLink(q.URL)
		}
		if files, err := gbFiles(id); err != nil {
			out["error"] = err.Error()
		} else {
			out["files"] = files
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
		return
	case "downloads":
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(recentDownloads())
		return
	}
	if action == "pick" {
		picked = pick(q.What)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	msg, err := "", error(nil)
	switch action {
	case "pick":
		if picked == "" {
			break
		}
		switch q.What {
		case "img-s1", "img-s13", "son-s1", "son-s13", "musique":
			msg, err = "Fichier d’intro enregistré.", s.setMedia(q.What, picked)
		case "dolphin":
			if !strings.EqualFold(filepath.Ext(picked), ".exe") {
				err = errors.New("choisissez Dolphin.exe")
				break
			}
			s.m.DolphinExe = picked
			msg, err = "Dolphin enregistré.", s.m.Save()
		case "game":
			var warn string
			warn, err = s.m.SetGame(q.Game, picked)
			if msg = warn; msg == "" {
				msg = "Jeu enregistré."
			}
		case "userdir":
			s.m.UserDir = picked
			msg, err = "Dossier utilisateur enregistré.", s.m.Save()
		case "zip", "folder":
			var mod *Mod
			var warn string
			mod, warn, err = s.m.Import(picked, q.Game)
			if err == nil {
				if msg = warn; msg == "" {
					msg = "« " + mod.Name + " » ajouté et activé."
				}
			}
		}
	case "admin-codes":
		switch {
		case !s.admin:
			err = errors.New("réservé au compte admin")
		case s.playing || s.running || dolphinRunning():
			err = errors.New("ferme d'abord le jeu et Dolphin")
		default:
			if err = s.m.SetCodes(q.Codes); err == nil {
				msg = "Enregistré. Les codes s'appliqueront au prochain lancement."
			}
		}
	case "avatar":
		err = s.m.SetAvatar(s.user, q.File)
	case "result":
		err = s.m.record(s.user, q.What, q.Opponent)
	case "update-url":
		switch {
		case !s.admin:
			err = errors.New("réservé au compte admin")
		case q.URL != "" && !strings.HasPrefix(q.URL, "https://"):
			err = errors.New("l'adresse doit commencer par https://")
		default:
			s.m.UpdateURL = q.URL
			msg, err = "Adresse enregistrée.", s.m.Save()
		}
	case "autodir":
		s.m.UserDir = ""
		msg, err = "Détection automatique rétablie.", s.m.Save()
	case "open":
		if !strings.HasPrefix(q.URL, "https://") {
			err = errors.New("lien refusé")
			break
		}
		openLink(q.URL)
		msg = "Ouvert dans ton navigateur. Le fichier apparaîtra ici une fois téléchargé."
	case "install":
		var path, warn string
		var mod *Mod
		if path, err = downloadPath(q.File); err == nil {
			mod, warn, err = s.m.Import(path, q.Game)
		}
		if err == nil {
			if msg = warn; msg == "" {
				msg = "« " + mod.Name + " » installé et activé."
			}
		}
	case "toggle":
		err = s.m.Toggle(q.Name)
	case "option":
		err = s.m.SetOption(q.Name, q.Patch, q.Opt, q.Choice)
	case "delete":
		if err = s.m.Delete(q.Name); err == nil {
			msg = "Mod supprimé."
		}
	case "online-play":
		msg, err = s.playOnline(q.Game, q.Mods, q.Kind)
	case "online-stop":
		if d := s.pad.Load(); d != nil {
			d.Set(PadState{})
		}
	case "play":
		if s.playing || s.running {
			err = errors.New("une partie est déjà en cours : ferme d'abord le jeu")
			break
		}
		if err = s.m.RestorePlayer2(); err != nil {
			break
		}
		if err = s.m.useSave(s.m.playedID(q.Game, q.Mods), s.user); err != nil {
			break
		}
		if q.Mods {
			if err = s.m.safety(s.m.playedID(q.Game, true), s.user); err != nil {
				break
			}
		}
		var args []string
		if args, err = s.m.launchArgs(q.Game, q.Mods); err == nil {
			if s.m.cheatsOn(q.Game) {
				// Les codes admin ne servent que quand le propriétaire est connecté.
				cheats := "False"
				if s.admin {
					cheats = "True"
				}
				args = append(args, "-C", "Dolphin.Core.EnableCheats="+cheats)
			}
			cmd := exec.Command(s.m.DolphinExe, args...)
			cmd.Dir = filepath.Dir(s.m.DolphinExe)
			if err = cmd.Start(); err == nil {
				s.running = true
				go renameDolphinWindow(uint32(cmd.Process.Pid))
				go s.follow(cmd, q.Game, s.user, time.Now())
				msg = "Lancement du jeu…"
			}
		}
	case "get-mod":
		err = s.startModInstall(q.Game, q.URL, q.Title, "", origin{q.ID, q.Replace})
	case "engine":
		s.startInstall()
	case "prefs":
		if q.Graphics != nil {
			if err = q.Graphics.check(); err != nil {
				break
			}
			s.m.Graphics = q.Graphics
		}
		if q.Controls != nil {
			if err = q.Controls.check(); err != nil {
				break
			}
			s.m.Controls = q.Controls
		}
		if q.Intro != nil {
			s.m.Intro = q.Intro
		}
		err = s.m.Save()
	case "profile-save":
		if err = s.m.SaveProfile(q.Game, q.Name); err == nil {
			msg = "Profil enregistré."
		}
	case "profile-apply":
		if err = s.m.ApplyProfile(q.Game, q.Name); err == nil {
			msg = "Profil « " + q.Name + " » activé."
		}
	case "profile-delete":
		s.m.removeProfile(q.Game, q.Name)
		err = s.m.Save()
	default:
		var known bool
		if msg, err, known = s.plus(action, q); !known {
			http.NotFound(w, r)
			return
		}
	}
	s.reply(w, msg, err)
}

// auth traite la connexion et bloque le reste tant que personne n'est connecté.
func (s *server) auth(w http.ResponseWriter, action string, q request) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	var err error
	msg := ""
	switch action {
	case "register":
		if err = s.m.Register(q.Name, q.Password, q.Confirm, q.Accept); err == nil {
			s.user, s.admin, err = s.m.Login(q.Name, q.Password)
			msg = "Compte créé. Bienvenue !"
		}
	case "login":
		var user string
		var admin bool
		if user, admin, err = s.m.Login(q.Name, q.Password); err == nil {
			s.user, s.admin = user, admin
		}
	case "logout":
		s.user, s.admin = "", false
	default:
		if s.user != "" {
			return false
		}
		err = errors.New("connecte-toi d'abord")
	}
	s.reply(w, msg, err)
	return true
}

func (s *server) players() []Player {
	if s.user == "" {
		return []Player{}
	}
	return s.m.ranking()
}

func (s *server) updateLink() string {
	if s.m.UpdateURL != "" {
		return s.m.UpdateURL
	}
	return updateURL
}

type updateProgress struct {
	Step  string `json:"step"`
	Done  int64  `json:"done"`
	Total int64  `json:"total"`
}

// update tourne sans bloquer le reste pendant le téléchargement.
func (s *server) update(w http.ResponseWriter, apply bool) {
	s.mu.Lock()
	link := s.updateLink()
	s.mu.Unlock()
	if !apply {
		out := map[string]any{"current": appVersion, "configured": link != "", "ready": s.ready.Load(), "changelog": changelog()}
		if link != "" {
			if m, err := checkUpdate(link); err != nil {
				out["error"] = err.Error()
			} else if m != nil {
				out["version"], out["notes"] = m.Version, m.Notes
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
		return
	}
	msg, err := "", errors.New("aucune adresse de mise à jour")
	if link != "" {
		var exe string
		if exe, err = os.Executable(); err == nil {
			s.upd.Lock()
			// Une seconde installation écraserait la sauvegarde du programme en cours.
			if s.ready.Load() {
				msg = "Mise à jour déjà installée. Relance Xenkiz."
			} else {
				installed := false
				msg, err = applyUpdate(link, exe, func(step string, done, total int64) {
					installed = installed || step == "install"
					s.prog.Store(&updateProgress{step, done, total})
				})
				s.ready.Store(installed && err == nil)
			}
			s.upd.Unlock()
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reply(w, msg, err)
}

// restart ferme ce Xenkiz et lance le programme fraîchement installé.
func (s *server) restart(w http.ResponseWriter) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var err error
	switch {
	case !s.ready.Load():
		err = errors.New("aucune mise à jour installée")
	case s.playing || s.running || s.status().Busy || s.job().Busy:
		err = errors.New("termine d'abord la partie ou l'installation en cours")
	default:
		err = relaunch(s.home)
	}
	s.reply(w, "", err)
}

// relaunch est remplacé pendant les tests.
var relaunch = func(home string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	// Sans cela, le nouveau programme rouvrirait la fenêtre de l'ancien.
	os.Remove(filepath.Join(home, "instance.txt"))
	if err := exec.Command(exe).Start(); err != nil {
		return err
	}
	// Laisse le temps à la réponse de partir.
	time.AfterFunc(700*time.Millisecond, func() { os.Exit(0) })
	return nil
}

// adminState ne détaille les codes qu'au propriétaire.
func (s *server) adminState() map[string]any {
	out := map[string]any{"open": s.admin}
	if s.admin {
		list := []map[string]any{}
		for _, c := range codes {
			game := "s13"
			if strings.HasPrefix(c.ID, "s1") && !strings.HasPrefix(c.ID, "s13") {
				game = "s1"
			}
			list = append(list, map[string]any{"id": c.ID, "game": game, "disc": c.Disc, "title": c.Title,
				"cat": c.Cat, "note": c.Note, "on": s.m.Admin != nil && slices.Contains(s.m.Admin.Codes, c.ID)})
		}
		out["codes"] = list
	}
	return out
}

// follow attend la fermeture du jeu et compte le temps de jeu.
func (s *server) follow(cmd *exec.Cmd, game, user string, start time.Time) {
	cmd.Wait()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.running = false
	s.m.addPlayer(user, game, start)
	s.m.addPlayTime(game, start)
}

// playOnline lance le jeu avec la manette de l'invité en joueur 2.
func (s *server) playOnline(game string, mods bool, kind string) (string, error) {
	if s.playing || dolphinRunning() {
		return "", errors.New("ferme d'abord Dolphin, puis relance la partie")
	}
	if err := s.m.useSave(s.m.playedID(game, mods), s.user); err != nil {
		return "", err
	}
	user := s.user
	if mods {
		if err := s.m.safety(s.m.playedID(game, true), user); err != nil {
			return "", err
		}
	}
	args, err := s.m.launchArgs(game, mods)
	if err != nil {
		return "", err
	}
	d := s.pad.Load()
	if d == nil {
		if d, err = startDSU(); err != nil {
			return "", err
		}
		s.pad.Store(d)
	}
	if err := s.m.ConfigurePlayer2(kind, d.port()); err != nil {
		return "", err
	}
	// Les commandes du joueur 2 restent prises en compte même hors premier plan.
	args = append(args, "-C", "Dolphin.Input.BackgroundInput=True")
	// Pas de codes contre un ami.
	args = append(args, "-C", "Dolphin.Core.EnableCheats=False")
	cmd := exec.Command(s.m.DolphinExe, args...)
	cmd.Dir = filepath.Dir(s.m.DolphinExe)
	if err := cmd.Start(); err != nil {
		s.m.RestorePlayer2()
		return "", err
	}
	s.playing = true
	start := time.Now()
	go renameDolphinWindow(uint32(cmd.Process.Pid))
	go func() {
		cmd.Wait()
		s.mu.Lock()
		defer s.mu.Unlock()
		s.playing = false
		s.m.RestorePlayer2()
		s.m.addPlayer(user, game, start)
		s.m.addPlayTime(game, start)
	}()
	return "Lancement du jeu… ton ami est le joueur 2.", nil
}

// upload reçoit un .zip glissé dans la fenêtre.
func (s *server) upload(w http.ResponseWriter, r *http.Request) {
	name := filepath.Base(strings.ReplaceAll(r.URL.Query().Get("name"), "\\", "/"))
	game := r.URL.Query().Get("game")
	msg, err := "", error(nil)
	tmp, err := os.MkdirTemp("", "smm-upload")
	if err == nil {
		defer os.RemoveAll(tmp)
		if !strings.EqualFold(filepath.Ext(name), ".zip") {
			err = errors.New("glissez un fichier .zip (pour un dossier, utilisez « Ajouter un dossier »)")
		} else {
			var f *os.File
			if f, err = os.Create(filepath.Join(tmp, name)); err == nil {
				_, err = io.Copy(f, r.Body)
				f.Close()
			}
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.user == "" {
		err = errors.New("connecte-toi d'abord")
	}
	if err == nil {
		var mod *Mod
		var warn string
		mod, warn, err = s.m.Import(filepath.Join(tmp, name), game)
		if err == nil {
			if msg = warn; msg == "" {
				msg = "« " + mod.Name + " » ajouté et activé."
			}
		}
	}
	s.reply(w, msg, err)
}

func run(home string) error {
	// Si le lanceur tourne déjà, on rouvre simplement sa fenêtre.
	instance := filepath.Join(home, "instance.txt")
	if old, err := os.ReadFile(instance); err == nil {
		if base, t, ok := strings.Cut(string(old), "/?t="); ok && strings.HasPrefix(base, "http://127.0.0.1:") {
			c := http.Client{Timeout: time.Second}
			if res, err := c.Get(base + "/api/ping?t=" + t); err == nil {
				body, _ := io.ReadAll(io.LimitReader(res.Body, 8))
				res.Body.Close()
				if string(body) == "smm" {
					openWindow(string(old))
					return nil
				}
			}
		}
	}
	m, err := Load(home)
	if err != nil {
		return errors.New("configuration illisible (" + err.Error() + ") dans " + home)
	}
	if m.DolphinExe == "" {
		m.DolphinExe = findDolphin()
	}
	if err := m.Save(); err != nil {
		return err
	}
	// Après une coupure pendant une partie en ligne, on remet les réglages de Dolphin.
	if !dolphinRunning() {
		m.RestorePlayer2()
	}
	// Reste de la mise à jour précédente.
	if exe, err := os.Executable(); err == nil {
		os.Remove(exe + ".old")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	b := make([]byte, 16)
	rand.Read(b)
	s := &server{home: home, m: m, token: hex.EncodeToString(b), host: l.Addr().String()}
	url := "http://" + s.host + "/?t=" + s.token
	os.WriteFile(instance, []byte(url), 0o600)
	s.seen.Store(time.Now().Add(90 * time.Second).UnixNano())
	// S'arrête quelques secondes après la fermeture de la fenêtre.
	go func() {
		for range time.Tick(time.Second) {
			if s.clients.Load() == 0 && !s.status().Busy && !s.job().Busy && time.Since(time.Unix(0, s.seen.Load())) > 5*time.Second {
				s.mu.Lock()
				// Si Dolphin tourne encore, les réglages seront remis au prochain démarrage.
				if !s.playing {
					s.m.RestorePlayer2()
				}
				os.Remove(instance)
				os.Exit(0)
			}
		}
	}()
	openWindow(url)
	return http.Serve(l, s.handler())
}
