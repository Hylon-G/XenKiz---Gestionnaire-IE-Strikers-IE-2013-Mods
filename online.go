// 1v1 en ligne : manette virtuelle du joueur 2 (protocole DSU lu par Dolphin)
// et réglages temporaires de Dolphin. La vidéo et le code à 5 chiffres sont dans online.js.
package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io/fs"
	"math"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// PadState est l'état de la manette de l'invité.
// Boutons : même ordre que la « manette standard » des navigateurs (bits 0 à 16).
type PadState struct {
	Buttons uint32  `json:"b"`
	LX      float64 `json:"lx"` // -1 à 1, bas = positif
	LY      float64 `json:"ly"`
	RX      float64 `json:"rx"`
	RY      float64 `json:"ry"`
}

// ---------- Serveur DSU (« cemuhook ») sur 127.0.0.1 ----------

const (
	dsuVersion = 0x100000
	dsuPorts   = 0x100001
	dsuData    = 0x100002
	// Sans nouvelles de l'invité, on relâche tout (joueur bloqué sinon).
	padTimeout = 700 * time.Millisecond
)

type dsu struct {
	conn    *net.UDPConn
	mu      sync.Mutex
	state   PadState
	updated time.Time
	subs    map[string]*subscriber
	counter uint32
	done    chan struct{}
}

type subscriber struct {
	addr *net.UDPAddr
	seen time.Time
}

func startDSU() (*dsu, error) {
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return nil, err
	}
	d := &dsu{conn: conn, subs: map[string]*subscriber{}, done: make(chan struct{})}
	go d.read()
	go d.tick()
	return d, nil
}

func (d *dsu) port() int { return d.conn.LocalAddr().(*net.UDPAddr).Port }

func (d *dsu) Close() {
	close(d.done)
	d.conn.Close()
}

func (d *dsu) Set(p PadState) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.state, d.updated = p, time.Now()
	d.broadcast()
}

// packet ajoute l'en-tête DSU et la somme de contrôle.
func packet(kind uint32, body []byte) []byte {
	b := make([]byte, 20+len(body))
	copy(b, "DSUS")
	binary.LittleEndian.PutUint16(b[4:], 1001)
	binary.LittleEndian.PutUint16(b[6:], uint16(4+len(body)))
	binary.LittleEndian.PutUint32(b[12:], 0x534D4D31)
	binary.LittleEndian.PutUint32(b[16:], kind)
	copy(b[20:], body)
	binary.LittleEndian.PutUint32(b[8:], crc32.ChecksumIEEE(b))
	return b
}

// padInfo : seule la manette 0 est branchée.
func padInfo(b []byte, id byte) {
	b[0] = id
	if id == 0 {
		b[1], b[2], b[3] = 2, 2, 1 // connectée, gyroscope complet, USB
		copy(b[4:10], []byte{0x53, 0x4D, 0x4D, 0, 0, 1})
		b[10] = 5
	}
}

func axis(v float64) byte {
	if math.IsNaN(v) {
		v = 0
	}
	v = math.Max(-1, math.Min(1, v))
	return byte(math.Round(128 + v*127))
}

func (d *dsu) data() []byte {
	p := d.state
	if time.Since(d.updated) > padTimeout {
		p = PadState{}
	}
	bit := func(n int) bool { return p.Buttons&(1<<n) != 0 }
	full := func(n int) byte {
		if bit(n) {
			return 255
		}
		return 0
	}
	b := make([]byte, 80)
	padInfo(b, 0)
	b[11] = 1
	d.counter++
	binary.LittleEndian.PutUint32(b[12:], d.counter)
	// Share, L3, R3, Options, croix : bits 0 à 7.
	for i, n := range []int{8, 10, 11, 9, 12, 15, 13, 14} {
		if bit(n) {
			b[16] |= 1 << i
		}
	}
	// L2, R2, L1, R1, triangle, rond, croix, carré.
	for i, n := range []int{6, 7, 4, 5, 3, 1, 0, 2} {
		if bit(n) {
			b[17] |= 1 << i
		}
	}
	if bit(16) {
		b[18] = 1
	}
	b[20], b[21] = axis(p.LX), axis(-p.LY)
	b[22], b[23] = axis(p.RX), axis(-p.RY)
	// Valeurs analogiques : gauche, bas, droite, haut, carré, croix, rond, triangle, R1, L1, R2, L2.
	for i, n := range []int{14, 13, 15, 12, 2, 0, 1, 3, 5, 4, 7, 6} {
		b[24+i] = full(n)
	}
	return packet(dsuData, b)
}

func (d *dsu) broadcast() {
	if len(d.subs) == 0 {
		return
	}
	msg := d.data()
	for k, s := range d.subs {
		if time.Since(s.seen) > 5*time.Second {
			delete(d.subs, k)
			continue
		}
		d.conn.WriteToUDP(msg, s.addr)
	}
}

func (d *dsu) tick() {
	t := time.NewTicker(10 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-d.done:
			return
		case <-t.C:
			d.mu.Lock()
			d.broadcast()
			d.mu.Unlock()
		}
	}
}

func (d *dsu) read() {
	buf := make([]byte, 128)
	for {
		n, addr, err := d.conn.ReadFromUDP(buf)
		if err != nil {
			select {
			case <-d.done:
				return
			default:
				continue // Windows signale ici la fermeture du port de Dolphin
			}
		}
		if n < 20 || string(buf[:4]) != "DSUC" {
			continue
		}
		switch binary.LittleEndian.Uint32(buf[16:]) {
		case dsuVersion:
			d.conn.WriteToUDP(packet(dsuVersion, []byte{0xE9, 0x03, 0, 0}), addr)
		case dsuPorts:
			if n < 24 {
				continue
			}
			count := int(binary.LittleEndian.Uint32(buf[20:]))
			for i := 0; i < count && i < 4 && 24+i < n; i++ {
				b := make([]byte, 12)
				padInfo(b, buf[24+i])
				d.conn.WriteToUDP(packet(dsuPorts, b), addr)
			}
		case dsuData:
			d.mu.Lock()
			d.subs[addr.String()] = &subscriber{addr, time.Now()}
			d.mu.Unlock()
		}
	}
}

// ---------- Réglages temporaires de Dolphin ----------

// padLines décrit la Wiimote 2 émulée selon le type choisi.
func padLines(kind string) ([]string, error) {
	lines := []string{"Device = DSUClient/0/SMM", "Source = 1"}
	add := func(prefix string, pairs ...string) {
		for i := 0; i < len(pairs); i += 2 {
			lines = append(lines, prefix+pairs[i]+" = "+pairs[i+1])
		}
	}
	stick := func(prefix, side string) {
		add(prefix, "Up", "`"+side+" Y+`", "Down", "`"+side+" Y-`", "Left", "`"+side+" X-`", "Right", "`"+side+" X+`")
	}
	switch kind {
	case "classic":
		add("", "Extension", "Classic")
		add("Classic/Buttons/", "A", "`Circle`", "B", "`Cross`", "X", "`Triangle`", "Y", "`Square`",
			"ZL", "`L2`", "ZR", "`R2`", "-", "`Share`", "+", "`Options`", "Home", "`PS`")
		add("Classic/Triggers/", "L", "`L1`", "R", "`R1`", "L-Analog", "`L1`", "R-Analog", "`R1`")
		add("Classic/D-Pad/", "Up", "`Pad N`", "Down", "`Pad S`", "Left", "`Pad W`", "Right", "`Pad E`")
		stick("Classic/Left Stick/", "Left")
		stick("Classic/Right Stick/", "Right")
	case "nunchuk":
		add("", "Extension", "Nunchuk")
		add("Buttons/", "A", "`Cross`", "B", "`R2`", "1", "`Square`", "2", "`Triangle`",
			"-", "`Share`", "+", "`Options`", "Home", "`PS`")
		add("D-Pad/", "Up", "`Pad N`", "Down", "`Pad S`", "Left", "`Pad W`", "Right", "`Pad E`")
		add("Nunchuk/Buttons/", "C", "`L1`", "Z", "`L2`")
		stick("Nunchuk/Stick/", "Left")
		stick("IR/", "Right")
		add("Shake/", "X", "`R1`", "Y", "`R1`", "Z", "`R1`")
	case "wiimote":
		add("Buttons/", "A", "`Square`", "B", "`R2`", "1", "`Cross`", "2", "`Circle`",
			"-", "`Share`", "+", "`Options`", "Home", "`PS`")
		add("D-Pad/", "Up", "`Pad N`|`Left Y+`", "Down", "`Pad S`|`Left Y-`",
			"Left", "`Pad W`|`Left X-`", "Right", "`Pad E`|`Left X+`")
		add("Options/", "Sideways Wiimote", "True")
		add("Shake/", "X", "`R1`", "Y", "`R1`", "Z", "`R1`")
	default:
		return nil, errors.New("type de manette inconnu")
	}
	return lines, nil
}

// swapSection remplace le contenu d'une section d'un fichier .ini et renvoie l'ancien.
// lines == nil retire la section.
func swapSection(path, name string, lines []string) (old []string, err error) {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var out []string
	inside, written := false, false
	emit := func() {
		if !written && lines != nil {
			out = append(out, "["+name+"]")
			out = append(out, lines...)
		}
		written = true
	}
	text := strings.TrimRight(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if text != "" {
		for _, l := range strings.Split(text, "\n") {
			head := strings.TrimSpace(strings.TrimPrefix(l, "\ufeff"))
			if strings.HasPrefix(head, "[") {
				inside = strings.EqualFold(head, "["+name+"]")
				if inside {
					old = []string{}
					emit()
					continue
				}
			}
			if inside {
				old = append(old, l)
			} else {
				out = append(out, l)
			}
		}
	}
	emit()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	return old, os.WriteFile(path, []byte(strings.Join(out, "\n")+"\n"), 0o644)
}

type iniBackup struct {
	Path    string   `json:"path"`
	Section string   `json:"section"`
	Present bool     `json:"present"`
	Lines   []string `json:"lines"`
}

func (m *Manager) restoreFile() string { return filepath.Join(m.Home, "online-restore.json") }

// ConfigurePlayer2 branche la manette de l'invité sur la Wiimote 2.
// Les réglages d'origine sont gardés et remis par RestorePlayer2.
func (m *Manager) ConfigurePlayer2(kind string, port int) error {
	pad, err := padLines(kind)
	if err != nil {
		return err
	}
	user := m.DolphinUserDir()
	if user == "" {
		return errors.New("dossier utilisateur de Dolphin introuvable (voir Réglages)")
	}
	if err := m.RestorePlayer2(); err != nil {
		return err
	}
	cfg := filepath.Join(user, "Config")
	backups := []iniBackup{
		{Path: filepath.Join(cfg, "WiimoteNew.ini"), Section: "Wiimote2"},
		{Path: filepath.Join(cfg, "DSUClient.ini"), Section: "Server"},
	}
	// La sauvegarde est écrite avant toute modification.
	for i := range backups {
		b := &backups[i]
		if b.Lines, b.Present, err = readSection(b.Path, b.Section); err != nil {
			return err
		}
	}
	data, err := json.Marshal(backups)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(m.Home, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(m.restoreFile(), data, 0o600); err != nil {
		return err
	}
	server := []string{"Enabled = True", fmt.Sprintf("Entries = SMM:127.0.0.1:%d;", port)}
	for i, lines := range [][]string{pad, server} {
		if _, err := swapSection(backups[i].Path, backups[i].Section, lines); err != nil {
			m.RestorePlayer2()
			return err
		}
	}
	return nil
}

func readSection(path, name string) (lines []string, present bool, err error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	inside := false
	for _, l := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		head := strings.TrimSpace(strings.TrimPrefix(l, "\ufeff"))
		if strings.HasPrefix(head, "[") {
			inside = strings.EqualFold(head, "["+name+"]")
			present = present || inside
		} else if inside && head != "" {
			lines = append(lines, l)
		}
	}
	return lines, present, nil
}

// RestorePlayer2 remet les réglages d'avant la partie en ligne, s'il y en a à remettre.
func (m *Manager) RestorePlayer2() error {
	data, err := os.ReadFile(m.restoreFile())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var backups []iniBackup
	if err := json.Unmarshal(data, &backups); err != nil {
		return err
	}
	for _, b := range backups {
		lines := b.Lines
		if b.Present && lines == nil {
			lines = []string{}
		}
		if !b.Present {
			lines = nil
		}
		if _, err := swapSection(b.Path, b.Section, lines); err != nil {
			return err
		}
	}
	return os.Remove(m.restoreFile())
}
