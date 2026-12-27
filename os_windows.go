// Parties propres à Windows : fenêtres de choix, fenêtre de l'application.
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")

	pMessageBox     = user32.NewProc("MessageBoxW")
	pForeground     = user32.NewProc("GetForegroundWindow")
	pDPIAware       = user32.NewProc("SetProcessDPIAware")
	pShellExecute   = shell32.NewProc("ShellExecuteW")
	pBrowseFolder   = shell32.NewProc("SHBrowseForFolderW")
	pPathFromIDList = shell32.NewProc("SHGetPathFromIDListW")
	pOpenFileName   = comdlg32.NewProc("GetOpenFileNameW")
	pCoInit         = ole32.NewProc("CoInitializeEx")
	pCoUninit       = ole32.NewProc("CoUninitialize")
	pCoTaskMemFree  = ole32.NewProc("CoTaskMemFree")

	pEnumWindows        = user32.NewProc("EnumWindows")
	pGetWindowThreadPID = user32.NewProc("GetWindowThreadProcessId")
	pIsWindowVisible    = user32.NewProc("IsWindowVisible")
	pGetWindowTextW     = user32.NewProc("GetWindowTextW")
	pSetWindowTextW     = user32.NewProc("SetWindowTextW")

	dialogMu sync.Mutex
)

type openFileName struct {
	size                       uint32
	owner, instance            uintptr
	filter, customFilter       *uint16
	maxCustFilter, filterIndex uint32
	file                       *uint16
	maxFile                    uint32
	fileTitle                  *uint16
	maxFileTitle               uint32
	initialDir, title          *uint16
	flags                      uint32
	fileOffset, fileExtension  uint16
	defExt                     *uint16
	custData, hook             uintptr
	templateName               *uint16
	reservedPtr                uintptr
	reserved, flagsEx          uint32
}

type browseInfo struct {
	owner, root    uintptr
	display, title *uint16
	flags          uint32
	callback       uintptr
	lParam         uintptr
	image          int32
}

func u(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

func openFile(title, label, pattern string) string {
	buf := make([]uint16, 32768)
	var filter []uint16
	for _, s := range []string{label, pattern} {
		filter = append(filter, syscall.StringToUTF16(s)...)
	}
	filter = append(filter, 0)
	owner, _, _ := pForeground.Call()
	o := openFileName{owner: owner, filter: &filter[0], file: &buf[0], maxFile: uint32(len(buf)), title: u(title),
		flags: 0x1000 | 0x800 | 0x8 | 0x80000}
	o.size = uint32(unsafe.Sizeof(o))
	if r, _, _ := pOpenFileName.Call(uintptr(unsafe.Pointer(&o))); r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func openFolder(title string) string {
	display := make([]uint16, 260)
	owner, _, _ := pForeground.Call()
	bi := browseInfo{owner: owner, display: &display[0], title: u(title), flags: 0x41}
	pidl, _, _ := pBrowseFolder.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return ""
	}
	defer pCoTaskMemFree.Call(pidl)
	buf := make([]uint16, 32768)
	pPathFromIDList.Call(pidl, uintptr(unsafe.Pointer(&buf[0])))
	return syscall.UTF16ToString(buf)
}

func pick(what string) string {
	dialogMu.Lock()
	defer dialogMu.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pCoInit.Call(0, 2)
	defer pCoUninit.Call()
	switch what {
	case "dolphin":
		return openFile("Où est Dolphin.exe ?", "Dolphin.exe", "Dolphin.exe;*.exe")
	case "game":
		return openFile("Choisissez le fichier du jeu", "Jeux Wii", "*.iso;*.wbfs;*.rvz;*.wia;*.ciso;*.gcz")
	case "zip":
		return openFile("Choisissez le mod", "Mods (zip ou image moddée)", "*.zip;*.iso;*.wbfs;*.rvz;*.wia;*.ciso;*.gcz")
	case "folder":
		return openFolder("Choisissez le dossier du mod (déjà extrait)")
	case "img-s1", "img-s13":
		return openFile("Choisissez l’image du jeu", "Images", "*.png;*.jpg;*.jpeg;*.webp")
	case "son-s1", "son-s13", "musique":
		return openFile("Choisissez le son", "Sons", "*.mp3;*.wav;*.ogg;*.m4a")
	case "userdir":
		return openFolder("Choisissez le dossier utilisateur de Dolphin")
	}
	return ""
}

var browserArgs []string

func openLink(url string) {
	pShellExecute.Call(0, uintptr(unsafe.Pointer(u("open"))), uintptr(unsafe.Pointer(u(url))), 0, 0, 1)
}

func browserExe() string {
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		if base == "" {
			continue
		}
		for _, rel := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
			if exe := filepath.Join(base, rel); isFile(exe) {
				return exe
			}
		}
	}
	return ""
}

// openWindow affiche l'interface dans une fenêtre sans barre d'adresse (Edge ou Chrome).
func openWindow(url string) {
	if exe := browserExe(); exe != "" && exec.Command(exe, "--app="+url, "--window-size=1120,800", "--start-maximized", "--autoplay-policy=no-user-gesture-required").Start() == nil {
		return
	}
	openLink(url)
}

func hideWindow(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

// renameDolphinWindow renomme en « Xenkiz » la fenêtre du Dolphin lancé par
// pid, dès qu'elle apparaît. À exécuter dans sa propre goroutine juste après
// cmd.Start() ; elle renvoie d'elle-même si rien n'apparaît en 20 secondes.
func renameDolphinWindow(pid uint32) {
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		var found uintptr
		cb := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
			if vis, _, _ := pIsWindowVisible.Call(hwnd); vis == 0 {
				return 1
			}
			var wpid uint32
			pGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&wpid)))
			if wpid != pid {
				return 1
			}
			found = hwnd
			return 0
		})
		pEnumWindows.Call(cb, 0)
		if found != 0 {
			buf := make([]uint16, 256)
			pGetWindowTextW.Call(found, uintptr(unsafe.Pointer(&buf[0])), 256)
			if syscall.UTF16ToString(buf) != "Xenkiz" {
				pSetWindowTextW.Call(found, uintptr(unsafe.Pointer(u("Xenkiz"))))
			}
			time.Sleep(300 * time.Millisecond)
			continue // la fenêtre peut réapparaître sous son nom d'origine
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// dolphinRunning évite de modifier les réglages d'un Dolphin déjà ouvert.
func dolphinRunning() bool {
	cmd := exec.Command("tasklist", "/FI", "IMAGENAME eq Dolphin.exe", "/NH")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	return err == nil && strings.Contains(strings.ToLower(string(out)), "dolphin.exe")
}

func findDolphin() string {
	home := os.Getenv("USERPROFILE")
	for _, base := range []string{os.Getenv("ProgramFiles"), filepath.Join(home, "Downloads"), filepath.Join(home, "Desktop"), filepath.Join(home, "Documents")} {
		for _, pat := range []string{`Dolphin*\Dolphin.exe`, `dolphin*\Dolphin-x64\Dolphin.exe`} {
			if found, _ := filepath.Glob(filepath.Join(base, pat)); len(found) > 0 && filepath.IsAbs(found[0]) {
				return found[0]
			}
		}
	}
	return ""
}

func main() {
	pDPIAware.Call()
	if err := run(filepath.Join(os.Getenv("APPDATA"), "StrikersModManager")); err != nil {
		pMessageBox.Call(0, uintptr(unsafe.Pointer(u("Erreur : "+err.Error()))), uintptr(unsafe.Pointer(u("Xenkiz"))), 0x10)
	}
}
