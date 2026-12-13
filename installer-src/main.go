// Instalador de TOPCRAFT - Deadlock Edition (Windows): sirve para SKlauncher y para el launcher oficial,
// porque los dos usan el mismo launcher_profiles.json dentro de .minecraft.
// Abre una interfaz local en el navegador, instala Forge, el actualizador y el perfil. También desinstala.
// El código está en el repo y GitHub Actions compila el .exe que se publica en Releases.
package main

import (
	"archive/zip"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

//go:embed assets/* ui.html
var files embed.FS

const (
	packName     = "TOPCRAFT - Deadlock Edition"
	profileID    = "topcraftdeadlock"
	mcVersion    = "1.20.1"
	forgeVersion = "47.4.29"
	packURL      = "https://raw.githubusercontent.com/Leaders-devs/TOPCRAFT-DEADLOCK/main/pack.toml"
	jreURL       = "https://api.adoptium.net/v3/binary/latest/17/ga/windows/x64/jre/hotspot/normal/eclipse"
	releasesURL  = "https://github.com/Leaders-devs/TOPCRAFT-DEADLOCK/releases/latest"
	baseJVMArgs  = "-XX:+UnlockExperimentalVMOptions -XX:+UseG1GC -XX:G1NewSizePercent=20 -XX:G1ReservePercent=20 -XX:MaxGCPauseMillis=50 -XX:G1HeapRegionSize=32M"
)

// installerVer lo pone el workflow con la versión del release (-ldflags -X); "dev" si se compila a mano.
var installerVer = "dev"

var forgeID = mcVersion + "-forge-" + forgeVersion

// ---------- eventos hacia la interfaz ----------

type event struct {
	Step  int    `json:"step"`
	Total int    `json:"total"`
	Msg   string `json:"msg"`
	Kind  string `json:"kind"` // info | ok | error | done
}

var (
	mu      sync.Mutex
	history []event
	subs    []chan event
	running bool
)

var totalSteps = 6

func emit(step int, kind, format string, a ...any) {
	e := event{Step: step, Total: totalSteps, Msg: fmt.Sprintf(format, a...), Kind: kind}
	mu.Lock()
	history = append(history, e)
	for _, c := range subs {
		select {
		case c <- e:
		default:
		}
	}
	mu.Unlock()
	logLine(e.Msg)
}

var logFile *os.File

func logLine(s string) {
	if logFile != nil {
		fmt.Fprintf(logFile, "[%s] %s\n", time.Now().Format("15:04:05"), s)
	}
}

// ---------- utilidades Windows ----------

func hidden(cmd *exec.Cmd) *exec.Cmd {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return cmd
}

// shortPath devuelve la ruta 8.3 (sin espacios) si existe; si no, la original.
func shortPath(p string) string {
	if !strings.Contains(p, " ") {
		return p
	}
	k := syscall.NewLazyDLL("kernel32.dll").NewProc("GetShortPathNameW")
	in, _ := syscall.UTF16PtrFromString(p)
	buf := make([]uint16, 1024)
	n, _, _ := k.Call(uintptr(unsafe.Pointer(in)), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 || int(n) > len(buf) {
		return p
	}
	return syscall.UTF16ToString(buf[:n])
}

// totalRAMMB devuelve la memoria física total en MB (0 si no se puede leer).
func totalRAMMB() int {
	type memStatusEx struct {
		Length, MemoryLoad                        uint32
		TotalPhys, AvailPhys, TotalPageFile       uint64
		AvailPageFile, TotalVirtual, AvailVirtual uint64
		AvailExtendedVirtual                      uint64
	}
	var m memStatusEx
	m.Length = uint32(unsafe.Sizeof(m))
	r, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&m)))
	if r == 0 {
		return 0
	}
	return int(m.TotalPhys >> 20)
}

// recommendedRAM elige cuánta memoria darle al juego según la de la PC.
func recommendedRAM(total int) int {
	switch {
	case total == 0:
		return 5120
	case total <= 8500:
		return 4096
	case total <= 12500:
		return 5120
	case total <= 17000:
		// 16 GB: con 6 GB el juego se quedaba sin memoria nativa (shaders + videos + mundo LAN)
		return 5120
	default:
		return 8192
	}
}

func mcDir() string       { return filepath.Join(os.Getenv("APPDATA"), ".minecraft") }
func gameDirPath() string { return filepath.Join(mcDir(), "modpacks", "topcraft-deadlock") }

// detectLaunchers mira qué launchers parecen estar instalados (los dos usan el mismo launcher_profiles.json).
func detectLaunchers() []string {
	var out []string
	appdata, local := os.Getenv("APPDATA"), os.Getenv("LOCALAPPDATA")
	if exists(filepath.Join(mcDir(), "sklauncher")) || exists(filepath.Join(appdata, "SKlauncher")) {
		out = append(out, "SKlauncher")
	}
	official := []string{
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Minecraft Launcher", "MinecraftLauncher.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Minecraft Launcher", "MinecraftLauncher.exe"),
		filepath.Join(local, "Packages", "Microsoft.4297127D64EC6_8wekyb3d8bbwe"),
		filepath.Join(mcDir(), "launcher_accounts_microsoft_store.json"),
		filepath.Join(mcDir(), "launcher_msa_credentials.bin"),
	}
	for _, p := range official {
		if p != "" && exists(p) {
			out = append(out, "Launcher oficial")
			break
		}
	}
	return out
}

func openBrowser(url string) {
	hidden(exec.Command("rundll32", "url.dll,FileProtocolHandler", url)).Start()
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func download(url, dst string, step int, label string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d al bajar %s", resp.StatusCode, label)
	}
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	total := resp.ContentLength
	var done int64
	buf := make([]byte, 64*1024)
	last := time.Now()
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				return werr
			}
			done += int64(n)
			if time.Since(last) > 700*time.Millisecond {
				if total > 0 {
					emit(step, "info", "Descargando %s… %d%%", label, done*100/total)
				} else {
					emit(step, "info", "Descargando %s… %d MB", label, done>>20)
				}
				last = time.Now()
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			return rerr
		}
	}
	f.Close()
	return os.Rename(tmp, dst)
}

func unzip(src, dst string) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, f := range r.File {
		p := filepath.Join(dst, f.Name)
		if !strings.HasPrefix(p, filepath.Clean(dst)+string(os.PathSeparator)) {
			continue
		}
		if f.FileInfo().IsDir() {
			os.MkdirAll(p, 0o755)
			continue
		}
		os.MkdirAll(filepath.Dir(p), 0o755)
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(p)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		out.Close()
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// ---------- pasos de instalación ----------

func findJava(mcDir, gameDir string) string {
	cands := []string{
		filepath.Join(mcDir, "runtime", "java-runtime-gamma", "windows-x64", "java-runtime-gamma", "bin", "javaw.exe"),
		filepath.Join(mcDir, "runtime", "java-runtime-gamma", "bin", "javaw.exe"),
		filepath.Join(os.Getenv("LOCALAPPDATA"), "Packages", "Microsoft.4297127D64EC6_8wekyb3d8bbwe", "LocalCache", "Local",
			"runtime", "java-runtime-gamma", "windows-x64", "java-runtime-gamma", "bin", "javaw.exe"),
	}
	if m, _ := filepath.Glob(filepath.Join(gameDir, "jre", "*", "bin", "javaw.exe")); len(m) > 0 {
		cands = append(cands, m...)
	}
	for _, c := range cands {
		if exists(c) {
			return c
		}
	}
	return ""
}

func install(ram int) {
	if ram < 2048 || ram > 32768 {
		ram = recommendedRAM(totalRAMMB())
	}
	defer func() {
		mu.Lock()
		running = false
		mu.Unlock()
	}()
	fail := func(step int, err error) {
		emit(step, "error", "Error: %v", err)
		emit(step, "error", "Pasale el archivo topcraft-instalador.log (en tu carpeta .minecraft) a Ulises.")
	}

	// 1. .minecraft
	mcDir := mcDir()
	emit(1, "info", "Buscando Minecraft en %s", mcDir)
	if err := os.MkdirAll(mcDir, 0o755); err != nil {
		fail(1, err)
		return
	}
	logFile, _ = os.OpenFile(filepath.Join(mcDir, "topcraft-instalador.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	profPath := filepath.Join(mcDir, "launcher_profiles.json")
	if !exists(profPath) {
		os.WriteFile(profPath, []byte(`{"profiles":{},"settings":{},"version":3}`), 0o644)
	}
	gameDir := gameDirPath()
	if err := os.MkdirAll(gameDir, 0o755); err != nil {
		fail(1, err)
		return
	}
	emit(1, "ok", "Carpeta del juego: %s", gameDir)

	// 2. archivos del actualizador
	emit(2, "info", "Copiando el actualizador…")
	for _, name := range []string{"topcraft-updater.jar", "packwiz-installer-bootstrap.jar", "packwiz-installer.jar", "icon.png"} {
		data, _ := files.ReadFile("assets/" + name)
		if err := os.WriteFile(filepath.Join(gameDir, name), data, 0o644); err != nil {
			fail(2, err)
			return
		}
	}
	emit(2, "ok", "Actualizador instalado")

	// 3. Java 17
	emit(3, "info", "Buscando Java 17…")
	java := findJava(mcDir, gameDir)
	if java == "" {
		emit(3, "info", "No se encontró; descargando Java 17 (unos 45 MB)…")
		zipPath := filepath.Join(gameDir, "jre.zip")
		if err := download(jreURL, zipPath, 3, "Java 17"); err != nil {
			fail(3, err)
			return
		}
		if err := unzip(zipPath, filepath.Join(gameDir, "jre")); err != nil {
			fail(3, err)
			return
		}
		os.Remove(zipPath)
		java = findJava(mcDir, gameDir)
		if java == "" {
			fail(3, fmt.Errorf("Java descargado pero no encontrado"))
			return
		}
	}
	emit(3, "ok", "Java: %s", java)

	// 4. Forge
	versionJSON := filepath.Join(mcDir, "versions", forgeID, forgeID+".json")
	if exists(versionJSON) {
		emit(4, "ok", "Forge %s ya estaba instalado", forgeVersion)
	} else {
		emit(4, "info", "Instalando Forge %s…", forgeVersion)
		inst := filepath.Join(os.TempDir(), "forge-"+mcVersion+"-"+forgeVersion+"-installer.jar")
		url := fmt.Sprintf("https://maven.minecraftforge.net/net/minecraftforge/forge/%s-%s/forge-%s-%s-installer.jar", mcVersion, forgeVersion, mcVersion, forgeVersion)
		if err := download(url, inst, 4, "Forge"); err != nil {
			fail(4, err)
			return
		}
		emit(4, "info", "Ejecutando el instalador de Forge (puede tardar un par de minutos)…")
		cmd := hidden(exec.Command(java, "-jar", inst, "--installClient", mcDir))
		cmd.Dir = os.TempDir()
		out, err := cmd.CombinedOutput()
		logLine(string(out))
		if err != nil || !exists(versionJSON) {
			fail(4, fmt.Errorf("falló la instalación de Forge (%v)", err))
			return
		}
		os.Remove(inst)
		emit(4, "ok", "Forge %s instalado", forgeVersion)
	}

	// 5. Mods (primera descarga)
	emit(5, "info", "Descargando los mods del pack (se abre una ventanita con el progreso)…")
	cmd := exec.Command(java, "-jar", filepath.Join(gameDir, "packwiz-installer-bootstrap.jar"),
		"--bootstrap-no-update", "--bootstrap-main-jar", filepath.Join(gameDir, "packwiz-installer.jar"),
		"-s", "client", "--pack-folder", gameDir, packURL)
	cmd.Dir = gameDir
	out, err := cmd.CombinedOutput()
	logLine(string(out))
	if err != nil {
		fail(5, fmt.Errorf("falló la descarga de mods (%v)", err))
		return
	}
	emit(5, "ok", "Mods descargados")
	if n, err := applyDefaults(gameDir); err != nil {
		logLine("No se pudo copiar la configuración por defecto: " + err.Error())
	} else if n > 0 {
		emit(5, "ok", "Configuración de video y sonido del pack aplicada (%d archivos)", n)
	}

	// 6. Perfil de SKlauncher
	emit(6, "info", "Creando el perfil en el launcher…")
	raw, err := os.ReadFile(profPath)
	if err != nil {
		fail(6, err)
		return
	}
	os.WriteFile(profPath+".topcraft-backup", raw, 0o644)
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		fail(6, fmt.Errorf("launcher_profiles.json inválido: %v", err))
		return
	}
	profiles, _ := doc["profiles"].(map[string]any)
	if profiles == nil {
		profiles = map[string]any{}
	}
	// SKlauncher puede cambiar el ID del perfil: reutilizamos el que apunte a nuestra carpeta.
	key := profileID
	for k, v := range profiles {
		if m, ok := v.(map[string]any); ok {
			if gd, _ := m["gameDir"].(string); strings.EqualFold(filepath.Clean(gd), filepath.Clean(gameDir)) {
				key = k
				break
			}
		}
	}
	now := time.Now().Format(time.RFC3339)
	created := now
	if old, ok := profiles[key].(map[string]any); ok {
		if c, ok := old["created"].(string); ok {
			created = c
		}
	}
	icon, _ := files.ReadFile("assets/icon.png")
	agent := shortPath(filepath.Join(gameDir, "topcraft-updater.jar"))
	profiles[key] = map[string]any{
		"name":          packName,
		"type":          "custom",
		"gameDir":       gameDir,
		"lastVersionId": forgeID,
		"memoryMax":     ram,
		"javaArgs":      fmt.Sprintf("-Xmx%dM %s -javaagent:%s", ram, baseJVMArgs, agent),
		"icon":          "data:image/png;base64," + base64.StdEncoding.EncodeToString(icon),
		"resolution":    map[string]any{"width": 1280, "height": 720, "fullscreen": false},
		"created":       created,
		"lastUsed":      now,
	}
	doc["profiles"] = profiles
	doc["selectedProfile"] = key
	pretty, _ := json.MarshalIndent(doc, "", "  ")
	if err := os.WriteFile(profPath, pretty, 0o644); err != nil {
		fail(6, err)
		return
	}
	emit(6, "ok", "Perfil \"%s\" creado con %d GB de memoria", packName, ram/1024)
	launcher := "tu launcher"
	if l := detectLaunchers(); len(l) == 1 {
		launcher = l[0]
	} else if len(l) > 1 {
		launcher = strings.Join(l, " o el ")
	}
	emit(6, "done", "¡Listo! Abrí %s, elegí TOPCRAFT - Deadlock Edition y jugá. Las actualizaciones se bajan solas al abrir el juego.", launcher)
}

// ---------- desinstalar ----------

func uninstall(keepWorlds bool) {
	defer func() {
		mu.Lock()
		running = false
		mu.Unlock()
	}()
	totalSteps = 2
	gameDir := gameDirPath()
	profPath := filepath.Join(mcDir(), "launcher_profiles.json")

	emit(1, "info", "Quitando el perfil del launcher…")
	if raw, err := os.ReadFile(profPath); err == nil {
		var doc map[string]any
		if json.Unmarshal(raw, &doc) == nil {
			os.WriteFile(profPath+".topcraft-backup", raw, 0o644)
			profiles, _ := doc["profiles"].(map[string]any)
			for k, v := range profiles {
				m, _ := v.(map[string]any)
				gd, _ := m["gameDir"].(string)
				if k == profileID || strings.EqualFold(filepath.Clean(gd), filepath.Clean(gameDir)) {
					delete(profiles, k)
				}
			}
			if sel, _ := doc["selectedProfile"].(string); sel != "" && profiles[sel] == nil {
				delete(doc, "selectedProfile")
			}
			pretty, _ := json.MarshalIndent(doc, "", "  ")
			os.WriteFile(profPath, pretty, 0o644)
		}
	}
	emit(1, "ok", "Perfil quitado")

	emit(2, "info", "Borrando archivos del pack…")
	entries, _ := os.ReadDir(gameDir)
	for _, e := range entries {
		n := strings.ToLower(e.Name())
		if keepWorlds && (n == "saves" || n == "screenshots") {
			continue
		}
		os.RemoveAll(filepath.Join(gameDir, e.Name()))
	}
	if !keepWorlds {
		os.Remove(gameDir)
		emit(2, "ok", "Carpeta borrada: %s", gameDir)
	} else {
		emit(2, "ok", "Se conservaron tus mundos y capturas en %s", gameDir)
	}
	emit(2, "done", "TOPCRAFT quedó desinstalado. Forge y tu Minecraft normal no se tocaron.")
}

// ---------- servidor de la interfaz ----------

func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		b, _ := files.ReadFile("ui.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(b)
	})
	mux.HandleFunc("/icon.png", func(w http.ResponseWriter, r *http.Request) {
		b, _ := files.ReadFile("assets/icon.png")
		w.Header().Set("Content-Type", "image/png")
		w.Write(b)
	})
	mux.HandleFunc("/info", func(w http.ResponseWriter, r *http.Request) {
		total := totalRAMMB()
		installed := exists(filepath.Join(gameDirPath(), "topcraft-updater.jar"))
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"version": installerVer, "launchers": detectLaunchers(), "ramTotal": total,
			"ramRecommended": recommendedRAM(total), "installed": installed, "gameDir": gameDirPath(), "releases": releasesURL,
		})
	})
	mux.HandleFunc("/start", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Ram int `json:"ram"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		mu.Lock()
		if !running {
			running = true
			history = nil
			totalSteps = 6
			go install(req.Ram)
		}
		mu.Unlock()
		w.WriteHeader(204)
	})
	mux.HandleFunc("/uninstall", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			KeepWorlds bool `json:"keepWorlds"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		mu.Lock()
		if !running {
			running = true
			history = nil
			go uninstall(req.KeepWorlds)
		}
		mu.Unlock()
		w.WriteHeader(204)
	})
	lastSeen := time.Now()
	mux.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		fl, _ := w.(http.Flusher)
		c := make(chan event, 256)
		mu.Lock()
		for _, e := range history {
			c <- e
		}
		subs = append(subs, c)
		mu.Unlock()
		tick := time.NewTicker(5 * time.Second)
		defer tick.Stop()
		for {
			select {
			case e := <-c:
				b, _ := json.Marshal(e)
				fmt.Fprintf(w, "data: %s\n\n", b)
			case <-tick.C:
				fmt.Fprint(w, ": ping\n\n")
			case <-r.Context().Done():
				return
			}
			mu.Lock()
			lastSeen = time.Now()
			mu.Unlock()
			if fl != nil {
				fl.Flush()
			}
		}
	})
	mux.HandleFunc("/quit", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(204)
		go func() { time.Sleep(300 * time.Millisecond); os.Exit(0) }()
	})
	// Se cierra solo si la página se cerró hace más de 2 minutos y no hay instalación en curso.
	go func() {
		for range time.Tick(15 * time.Second) {
			mu.Lock()
			idle := !running && time.Since(lastSeen) > 2*time.Minute
			mu.Unlock()
			if idle {
				os.Exit(0)
			}
		}
	}()
	go openBrowser("http://" + ln.Addr().String() + "/")
	http.Serve(ln, mux)
}

// applyDefaults copia config/topcraft/defaults/** a la carpeta del juego (options.txt, shaders, Embeddium…)
// si todavía no se aplicó esa versión. Es lo mismo que hace el actualizador al abrir el juego, pero acá
// queda listo desde la instalación, sin depender del launcher. Devuelve cuántos archivos copió.
func applyDefaults(gameDir string) (int, error) {
	src := filepath.Join(gameDir, "config", "topcraft", "defaults")
	if st, err := os.Stat(src); err != nil || !st.IsDir() {
		return 0, nil
	}
	version := "1"
	if b, err := os.ReadFile(filepath.Join(src, "version.txt")); err == nil && strings.TrimSpace(string(b)) != "" {
		version = strings.TrimSpace(string(b))
	}
	flag := filepath.Join(gameDir, "config", "topcraft", ".defaults-aplicados")
	if b, err := os.ReadFile(flag); err == nil && strings.TrimSpace(string(b)) == version {
		return 0, nil
	}
	n := 0
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil || rel == "version.txt" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		dst := filepath.Join(gameDir, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return err
		}
		n++
		return nil
	})
	if err != nil {
		return n, err
	}
	return n, os.WriteFile(flag, []byte(version), 0o644)
}
