// Actions des outils, du tournoi et de l'ambiance.
package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
)

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// tools décrit l'état des outils pour un jeu.
func (s *server) tools(w http.ResponseWriter, q request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.m.playedID(q.Game, true)
	writeJSON(w, map[string]any{"backups": s.m.backups(s.user, id), "conflicts": s.m.conflicts(q.Game), "checks": s.m.diagnose(q.Game)})
}

type modUpdate struct {
	Name string `json:"name"`
	ID   int    `json:"id"`
	URL  string `json:"url"`
	File string `json:"file"`
}

// modUpdates interroge GameBanana sans bloquer le reste du programme.
func (s *server) modUpdates(w http.ResponseWriter, q request) {
	s.mu.Lock()
	var tracked []Mod
	for _, mod := range s.m.Mods {
		if mod.Game == q.Game && mod.Banana != 0 && mod.Enabled {
			tracked = append(tracked, *mod)
		}
	}
	s.mu.Unlock()
	list, failed := []modUpdate{}, 0
	for _, mod := range tracked {
		files, err := gbFiles(mod.Banana)
		if err != nil {
			failed++
		} else if files[0].date > mod.FileDate {
			list = append(list, modUpdate{mod.Name, mod.Banana, files[0].URL, files[0].Name})
		}
	}
	writeJSON(w, map[string]any{"updates": list, "checked": len(tracked), "failed": failed})
}

// plus traite les nouvelles actions ; le verrou général est déjà pris.
func (s *server) plus(action string, q request) (msg string, err error, known bool) {
	busy := s.playing || s.running || dolphinRunning()
	switch action {
	case "restore":
		if busy {
			return "", errors.New("ferme d'abord le jeu"), true
		}
		if err = s.m.restore(s.m.playedID(q.Game, true), s.user, q.File); err == nil {
			msg, err = "Partie restaurée. L'ancienne a été mise de côté.", s.m.Save()
		}
	case "tournament-new":
		var t *Tournament
		if t, err = newTournament(q.Names); err == nil {
			s.m.Tournament = t
			err = s.m.Save()
		}
	case "tournament-win":
		if s.m.Tournament == nil {
			return "", errors.New("aucun tournoi"), true
		}
		if err = s.m.Tournament.win(q.Round, q.Index, q.Name); err == nil {
			err = s.m.Save()
		}
	case "tournament-end":
		s.m.Tournament = nil
		err = s.m.Save()
	case "ambiance":
		if !slices.Contains([]int{0, 1, 2}, q.Level) {
			return "", errors.New("réglage inconnu"), true
		}
		s.m.Ambiance = &Ambiance{q.Level, q.Thunder}
		err = s.m.Save()
	default:
		return "", nil, false
	}
	return msg, err, true
}
