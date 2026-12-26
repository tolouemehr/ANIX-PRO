// ANIX offline launcher for Windows 7+: serves the bundled web build on localhost and opens it in Chrome / Edge /
// Firefox (app window when Chrome or Edge is found). Built with Go 1.20, the last Go release that runs on Windows 7.
package main

import (
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func main() {
	exe, _ := os.Executable()
	root := filepath.Join(filepath.Dir(exe), "app")
	ln, err := net.Listen("tcp", "127.0.0.1:47321")
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			panic(err)
		}
	}
	fs := http.FileServer(http.Dir(root))
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".wasm") {
			w.Header().Set("Content-Type", "application/wasm")
		}
		w.Header().Set("Cache-Control", "no-cache")
		fs.ServeHTTP(w, r)
	})
	url := "http://" + ln.Addr().String() + "/"
	go open(url)
	http.Serve(ln, h)
}

func open(url string) {
	pf := []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LocalAppData")}
	for _, base := range pf {
		if base == "" {
			continue
		}
		for _, rel := range []string{`Google\Chrome\Application\chrome.exe`, `Microsoft\Edge\Application\msedge.exe`} {
			p := filepath.Join(base, rel)
			if _, err := os.Stat(p); err == nil {
				if exec.Command(p, "--app="+url, "--window-size=480,900").Start() == nil {
					return
				}
			}
		}
	}
	for _, base := range pf {
		if base == "" {
			continue
		}
		p := filepath.Join(base, `Mozilla Firefox\firefox.exe`)
		if _, err := os.Stat(p); err == nil {
			if exec.Command(p, url).Start() == nil {
				return
			}
		}
	}
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}
