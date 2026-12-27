// Nouveautés de chaque version (notes.txt), embarquées dans le programme.
package main

import (
	_ "embed"
	"strings"
)

//go:embed notes.txt
var notesText string

type release struct {
	Version string   `json:"version"`
	Items   []string `json:"items"`
}

// changelog liste les versions, la plus récente en premier.
func changelog() []release {
	var out []release
	for _, l := range strings.Split(notesText, "\n") {
		l = strings.TrimSpace(l)
		if v, ok := strings.CutPrefix(l, "## "); ok {
			out = append(out, release{Version: v})
		} else if item, ok := strings.CutPrefix(l, "- "); ok && len(out) > 0 {
			out[len(out)-1].Items = append(out[len(out)-1].Items, item)
		}
	}
	return out
}
