//go:build windows

package main

// Vector wire-pod 트레이 — 포터블 + 설정(웹 폼)
//   · 모든 경로는 실행 exe 기준(baseDir) 상대
//   · settings.json 하나로 TTS/STT/LLM 주소를 관리, 저장하면 chipper 재시작
//   · 설정 UI 는 127.0.0.1:8099 의 로컬 페이지(브라우저) — systray 와 같은 스레드 충돌 없음
//   · chipper 에는 환경변수(EXTERNAL_STT_URL / LOCAL_TTS_URL / LOCAL_TTS_STREAM_URL)로 주입

import (
	"crypto/x509"
	_ "embed"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"html"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/getlantern/systray"
	"github.com/grandcat/zeroconf"
)

//go:embed pod32x32.ico
var iconData []byte

const (
	appVersion     = "vector-pod-2026.12.05b"
	settingsAddr   = "127.0.0.1:8099"
	settingsPageUI = "http://127.0.0.1:8099/"
)

// Settings 는 포터블 폴더 루트의 settings.json 하나로 관리한다.
type Settings struct {
	TTSURL       string  `json:"tts_url"`
	TTSStreamURL string  `json:"tts_stream_url"`
	STTURL       string  `json:"stt_url"`
	LLMEndpoint  string  `json:"llm_endpoint"`
	LLMModel     string  `json:"llm_model"`
	LLMKey       string  `json:"llm_key"`
	Temp         float64 `json:"temp"`
	TopP         float64 `json:"top_p"`
	STTLanguage  string  `json:"stt_language"`
}

var (
	baseDir string
	logFile *os.File
	chipper *exec.Cmd
	mu      sync.Mutex
	mdnsSrv *zeroconf.Server
	mdnsIP  string
)

// ---- 단일 인스턴스(트레이) ----------------------------------------------
var (
	k32              = syscall.NewLazyDLL("kernel32.dll")
	procCreateMutexW = k32.NewProc("CreateMutexW")
)

// alreadyRunning 은 전역 뮤텍스를 이미 누가 잡고 있으면 true.
// 핸들은 프로세스가 끝날 때까지 닫지 않는다(그래야 다른 인스턴스가 계속 막힌다).
func alreadyRunning(name string) bool {
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return false
	}
	h, _, callErr := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(p)))
	if h == 0 {
		return false
	}
	if e, ok := callErr.(syscall.Errno); ok && e == 183 { // ERROR_ALREADY_EXISTS
		return true
	}
	return false
}

func defaultSettings() Settings {
	return Settings{
		TTSURL:       "http://<GPU2080>:8791/v1/audio/speech",
		TTSStreamURL: "http://<GPU2080>:8791/v1/audio/speech_stream",
		STTURL:       "http://<GPU2080>:8792/transcribe",
		LLMEndpoint:  "http://<BC250>:5001/v1",
		LLMModel:     "koboldcpp/gemma-4-12b-it-uncensored.i1-Q4_K_M",
		LLMKey:       "bc250",
		Temp:         0.9,
		TopP:         0.95,
		STTLanguage:  "ko-KR",
	}
}

func settingsPath() string { return filepath.Join(baseDir, "settings.json") }
func chipperDir() string   { return filepath.Join(baseDir, "wire-pod", "chipper") }
func certsDir() string     { return filepath.Join(baseDir, "wire-pod", "certs") }
func apiConfigPath() string {
	return filepath.Join(chipperDir(), "apiConfig.json")
}

func loadSettings() Settings {
	s := defaultSettings()
	b, err := os.ReadFile(settingsPath())
	if err != nil {
		saveSettings(s)
		return s
	}
	if json.Unmarshal(b, &s) != nil {
		return defaultSettings()
	}
	d := defaultSettings()
	if s.TTSURL == "" {
		s.TTSURL = d.TTSURL
	}
	if s.TTSStreamURL == "" {
		s.TTSStreamURL = d.TTSStreamURL
	}
	if s.STTURL == "" {
		s.STTURL = d.STTURL
	}
	if s.STTLanguage == "" {
		s.STTLanguage = d.STTLanguage
	}
	return s
}

func saveSettings(s Settings) {
	b, _ := json.MarshalIndent(s, "", "  ")
	os.WriteFile(settingsPath(), b, 0644)
}

// applyToAPIConfig 는 접속 관련 값만 apiConfig.json 에 반영한다(페르소나 prompt 는 보존).
func applyToAPIConfig(s Settings) {
	raw, err := os.ReadFile(apiConfigPath())
	if err != nil {
		return
	}
	var cfg map[string]interface{}
	if json.Unmarshal(raw, &cfg) != nil {
		return
	}
	kg, _ := cfg["knowledge"].(map[string]interface{})
	if kg == nil {
		kg = map[string]interface{}{}
		cfg["knowledge"] = kg
	}
	kg["enable"] = true
	kg["provider"] = "custom"
	kg["endpoint"] = s.LLMEndpoint
	kg["model"] = s.LLMModel
	kg["key"] = s.LLMKey
	kg["temp"] = s.Temp
	kg["top_p"] = s.TopP

	stt, _ := cfg["STT"].(map[string]interface{})
	if stt == nil {
		stt = map[string]interface{}{}
		cfg["STT"] = stt
	}
	stt["provider"] = "external"
	stt["language"] = s.STTLanguage

	srv, _ := cfg["server"].(map[string]interface{})
	if srv == nil {
		srv = map[string]interface{}{}
		cfg["server"] = srv
	}
	srv["epconfig"] = true
	if _, ok := srv["port"]; !ok {
		srv["port"] = "443"
	}
	cfg["pastinitialsetup"] = true

	out, err := json.MarshalIndent(cfg, "", " ")
	if err != nil {
		return
	}
	os.WriteFile(apiConfigPath(), out, 0644)
}

func localIPv4() string {
	cfgPath := filepath.Join(baseDir, "escapepod_ip.txt")
	if b, err := os.ReadFile(cfgPath); err == nil {
		if s := strings.TrimSpace(string(b)); net.ParseIP(s) != nil {
			return s
		}
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipnet.IP.To4()
			if ip != nil && ip.IsPrivate() {
				return ip.String()
			}
		}
	}
	return ""
}

func startMDNS() {
	ip := localIPv4()
	if ip == "" {
		systray.SetTooltip("mDNS: private IPv4 not found")
		return
	}
	if srv, err := zeroconf.RegisterProxy("escapepod", "_http._tcp", "local.", 8080,
		"escapepod.local.", []string{ip}, []string{"path=/"}, nil); err == nil {
		mdnsSrv = srv
		mdnsIP = ip
	} else {
		systray.SetTooltip("mDNS 등록 실패: " + err.Error())
	}
}

func stopMDNS() {
	if mdnsSrv != nil {
		mdnsSrv.Shutdown()
		mdnsSrv = nil
	}
}

func certMatchesCurrentIP() bool {
	data, err := os.ReadFile(filepath.Join(certsDir(), "cert.crt"))
	if err != nil {
		return false
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return false
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return false
	}
	ip := localIPv4()
	if ip == "" {
		return true
	}
	target := net.ParseIP(ip)
	for _, cip := range cert.IPAddresses {
		if cip.Equal(target) {
			return true
		}
	}
	return false
}

func ensureCert() {
	if certMatchesCurrentIP() {
		systray.SetTooltip("인증서 정상 (현재 IP 포함)")
		return
	}
	client := &http.Client{Timeout: 5 * time.Second}
	for i := 0; i < 30; i++ {
		time.Sleep(1 * time.Second)
		resp, err := client.Post("http://127.0.0.1:8080/api/generate_certs", "application/json", nil)
		if err != nil {
			continue
		}
		resp.Body.Close()
		if resp.StatusCode == 200 {
			time.Sleep(500 * time.Millisecond)
			stopChipper()
			time.Sleep(700 * time.Millisecond)
			startChipper()
			systray.SetTooltip("인증서 재생성 완료 - Vector를 재인증하세요")
			return
		}
	}
	systray.SetTooltip("인증서 생성 실패 (웹 UI에서 직접 생성)")
}

func startChipper() {
	mu.Lock()
	defer mu.Unlock()
	if chipper != nil && chipper.Process != nil {
		return
	}
	s := loadSettings()
	os.MkdirAll(filepath.Join(baseDir, "logs"), 0755)
	if logFile == nil {
		f, err := os.OpenFile(filepath.Join(baseDir, "logs", "chipper.log"),
			os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err == nil {
			logFile = f
		}
	}
	dir := chipperDir()
	cmd := exec.Command(filepath.Join(dir, "VectorPod.exe"))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"STT_SERVICE=external",
		"DEBUG_LOGGING=true",
		"STT_LANGUAGE="+s.STTLanguage,
		"EXTERNAL_STT_URL="+s.STTURL,
		"LOCAL_TTS_URL="+s.TTSURL,
		"LOCAL_TTS_STREAM_URL="+s.TTSStreamURL,
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if logFile != nil {
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	}
	if err := cmd.Start(); err != nil {
		systray.SetTooltip("chipper 시작 실패: " + err.Error())
		return
	}
	chipper = cmd
}

func stopChipper() {
	mu.Lock()
	defer mu.Unlock()
	if chipper == nil || chipper.Process == nil {
		return
	}
	chipper.Process.Kill()
	time.Sleep(300 * time.Millisecond)
	chipper = nil
}

func restartChipper() {
	stopChipper()
	time.Sleep(700 * time.Millisecond)
	startChipper()
}

func openBrowser(url string) {
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

func openWebUI()     { openBrowser("http://localhost:8080") }
func openSettings()  { openBrowser(settingsPageUI) }
func openSettingsFile() {
	exec.Command("notepad.exe", settingsPath()).Start()
}

// ---------- 로컬 설정 페이지 ----------

func settingsHTML(s Settings, saved bool) string {
	esc := html.EscapeString
	banner := ""
	if saved {
		banner = `<div class="ok">저장했습니다. chipper 를 재시작합니다.</div>`
	}
	field := func(label, name, value, hint string) string {
		return fmt.Sprintf(`<label>%s<input name="%s" value="%s"><span class="hint">%s</span></label>`,
			esc(label), esc(name), esc(value), esc(hint))
	}
	return `<!doctype html><html lang="ko"><head><meta charset="utf-8">
<title>Vector — 접속 설정</title>
<style>
 body{background:#101418;color:#e6edf3;font:14px/1.5 "Malgun Gothic",sans-serif;margin:0;padding:28px}
 h1{font-size:18px;margin:0 0 4px}
 .sub{color:#8b949e;margin-bottom:18px}
 form{max-width:720px}
 label{display:block;margin:14px 0 0;font-weight:600}
 input{width:100%;box-sizing:border-box;margin-top:6px;padding:9px 11px;border-radius:8px;
   border:1px solid #30363d;background:#161b22;color:#e6edf3;font:inherit}
 .hint{display:block;margin-top:4px;color:#7d8590;font-weight:400;font-size:12px}
 .row{display:flex;gap:16px}
 .row>label{flex:1}
 button{margin-top:22px;padding:10px 18px;border-radius:8px;border:0;background:#238636;color:#fff;
   font:inherit;font-weight:700;cursor:pointer}
 button:hover{background:#2ea043}
 .ok{margin:0 0 16px;padding:10px 14px;border-radius:8px;background:#1f6f3f;color:#d7ffe6}
 .foot{margin-top:26px;color:#7d8590;font-size:12px;max-width:720px}
 code{background:#161b22;padding:1px 5px;border-radius:4px}
</style></head><body>
<h1>Vector — 접속 설정</h1>
<div class="sub">` + esc(appVersion) + ` · 저장하면 <code>settings.json</code> 에 기록되고 chipper 가 자동 재시작됩니다.</div>
` + banner + `
<form method="post" action="/save">
 ` + field("TTS 주소", "tts_url", s.TTSURL, "OpenAI 호환 /v1/audio/speech") + `
 ` + field("TTS 스트리밍 주소", "tts_stream_url", s.TTSStreamURL, "/v1/audio/speech_stream (없으면 일반 주소로 동작)") + `
 ` + field("STT 주소", "stt_url", s.STTURL, "/transcribe · raw PCM16 16kHz mono") + `
 ` + field("LLM 엔드포인트", "llm_endpoint", s.LLMEndpoint, "OpenAI 호환 /v1 (예: http://<ip>:5001/v1)") + `
 ` + field("LLM 모델 이름", "llm_model", s.LLMModel, "/v1/models 의 id 그대로") + `
 ` + field("LLM API 키", "llm_key", s.LLMKey, "로컬이면 아무 문자열") + `
 ` + field("STT 언어", "stt_language", s.STTLanguage, "ko-KR / en-US") + `
 <div class="row">
  ` + field("temperature", "temp", fmt.Sprintf("%.2f", s.Temp), "") + `
  ` + field("top_p", "top_p", fmt.Sprintf("%.2f", s.TopP), "") + `
 </div>
 <button type="submit">저장 후 chipper 재시작</button>
</form>
<div class="foot">
 페르소나(이름·말투)는 이 화면이 아니라 <b>웹 UI → Knowledge Graph</b> 에서 설정합니다.<br>
 VPN 예외(프로그램 단위) 1개: <code>VectorPod.exe</code> (트레이·chipper 같은 이름)
</div>
</body></html>`
}

func startSettingsServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, settingsHTML(loadSettings(), r.URL.Query().Get("ok") == "1"))
	})
	mux.HandleFunc("/save", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		_ = r.ParseForm()
		s := loadSettings()
		take := func(key string, dst *string) {
			if v := strings.TrimSpace(r.FormValue(key)); v != "" {
				*dst = v
			}
		}
		take("tts_url", &s.TTSURL)
		take("tts_stream_url", &s.TTSStreamURL)
		take("stt_url", &s.STTURL)
		take("llm_endpoint", &s.LLMEndpoint)
		take("llm_model", &s.LLMModel)
		take("llm_key", &s.LLMKey)
		take("stt_language", &s.STTLanguage)
		if v, err := strconv.ParseFloat(strings.TrimSpace(r.FormValue("temp")), 64); err == nil && v > 0 {
			s.Temp = v
		}
		if v, err := strconv.ParseFloat(strings.TrimSpace(r.FormValue("top_p")), 64); err == nil && v > 0 {
			s.TopP = v
		}
		saveSettings(s)
		applyToAPIConfig(s)
		go restartChipper()
		http.Redirect(w, r, "/?ok=1", http.StatusSeeOther)
	})
	go func() {
		if err := http.ListenAndServe(settingsAddr, mux); err != nil {
			systray.SetTooltip("설정 페이지 시작 실패: " + err.Error())
		}
	}()
}

func onReady() {
	systray.SetIcon(iconData)
	systray.SetTitle("Vector")
	systray.SetTooltip("Vector 시작 중...")

	mSettings := systray.AddMenuItem("설정 (접속 경로)...", "")
	mWeb := systray.AddMenuItem("웹 UI 열기", "")
	mRestart := systray.AddMenuItem("chipper 재시작", "")
	mMusicStop := systray.AddMenuItem("음악 중단", "")
	mCert := systray.AddMenuItem("인증서 재생성 (IP 변경 시)", "")
	mSettingsFile := systray.AddMenuItem("settings.json 열기", "")
	systray.AddSeparator()
	mLogs := systray.AddMenuItem("로그 폴더 열기", "")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("종료", "")

	s := loadSettings()
	applyToAPIConfig(s)
	startSettingsServer()
	startMDNS()
	startChipper()
	go ensureCert()

	go func() {
		for {
			select {
			case <-mSettings.ClickedCh:
				openSettings()
			case <-mWeb.ClickedCh:
				openWebUI()
			case <-mMusicStop.ClickedCh:
				go stopMusic()
			case <-mRestart.ClickedCh:
				restartChipper()
			case <-mCert.ClickedCh:
				go ensureCert()
			case <-mSettingsFile.ClickedCh:
				openSettingsFile()
			case <-mLogs.ClickedCh:
				exec.Command("explorer", filepath.Join(baseDir, "logs")).Start()
			case <-mQuit.ClickedCh:
				stopChipper()
				stopMDNS()
				systray.Quit()
				return
			}
		}
	}()

	go func() {
		for {
			time.Sleep(10 * time.Second)
			mu.Lock()
			dead := chipper != nil && chipper.ProcessState != nil && chipper.ProcessState.Exited()
			if dead {
				chipper = nil
			}
			mu.Unlock()
			if dead {
				startChipper()
			}
			ip := mdnsIP
			if ip == "" {
				ip = "-"
			}
			cur := loadSettings()
			systray.SetTooltip(fmt.Sprintf("Vector %s\nescapepod.local -> %s\n웹 UI: localhost:8080\nTTS %s\nSTT %s",
				appVersion, ip, cur.TTSURL, cur.STTURL))
		}
	}()
}

func onExit() {
	stopChipper()
	stopMDNS()
	if logFile != nil {
		logFile.Close()
	}
}

func stopMusic() {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post("http://127.0.0.1:8080/api/stop_music", "application/json", nil)
	if err != nil {
		systray.SetTooltip("음악 중단 실패: " + err.Error())
		return
	}
	defer resp.Body.Close()
	systray.SetTooltip("음악 중단됨")
}

func main() {
	if alreadyRunning(`Global\VectorPod_3540`) {
		return // 이미 실행 중 — 조용히 종료(트레이·chipper 모두 만들지 않는다)
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	baseDir = filepath.Dir(exe)
	systray.Run(onReady, onExit)
}
