//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	user32  = syscall.NewLazyDLL("user32.dll")
	shell32 = syscall.NewLazyDLL("shell32.dll")
	ole32   = syscall.NewLazyDLL("ole32.dll")

	pForeground     = user32.NewProc("GetForegroundWindow")
	pBrowseFolder   = shell32.NewProc("SHBrowseForFolderW")
	pPathFromIDList = shell32.NewProc("SHGetPathFromIDListW")
	pCoInit         = ole32.NewProc("CoInitializeEx")
	pCoUninit       = ole32.NewProc("CoUninitialize")
	pCoTaskMemFree  = ole32.NewProc("CoTaskMemFree")
)

type browseInfo struct {
	owner, root    uintptr
	display, title *uint16
	flags          uint32
	callback       uintptr
	lParam         uintptr
	image          int32
}

func u16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

// browseFolder ouvre la boîte de dialogue native "choisir un dossier".
func browseFolder() string {
	pCoInit.Call(0, 2)
	defer pCoUninit.Call()
	display := make([]uint16, 260)
	owner, _, _ := pForeground.Call()
	bi := browseInfo{owner: owner, display: &display[0], title: u16("Choisissez le dossier d'installation"), flags: 0x41}
	pidl, _, _ := pBrowseFolder.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return ""
	}
	defer pCoTaskMemFree.Call(pidl)
	buf := make([]uint16, 32768)
	pPathFromIDList.Call(pidl, uintptr(unsafe.Pointer(&buf[0])))
	return syscall.UTF16ToString(buf)
}

// shortcut crée <folder>\Xenkiz.lnk via le composant COM standard de
// Windows (WScript.Shell) — la même technique qu'utilisent la plupart des
// installateurs ; aucun fichier n'est modifié ou injecté.
func shortcut(target, workDir, folder string) error {
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	lnk := filepath.Join(folder, "Xenkiz.lnk")
	ps := fmt.Sprintf(
		`$s=(New-Object -COM WScript.Shell).CreateShortcut('%s');$s.TargetPath='%s';$s.WorkingDirectory='%s';$s.Save()`,
		lnk, target, workDir)
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", ps)
	return cmd.Run()
}

func browserExe() string {
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		if base == "" {
			continue
		}
		for _, rel := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
			p := filepath.Join(base, rel)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	return ""
}

// openWindow affiche l'installeur dans une fenêtre sans barre d'adresse
// (Edge ou Chrome en mode app), avec repli sur le navigateur par défaut.
func openWindow(url string) {
	if exe := browserExe(); exe != "" {
		cmd := exec.Command(exe, "--app="+url, "--window-size=480,680")
		if cmd.Start() == nil {
			return
		}
	}
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}
