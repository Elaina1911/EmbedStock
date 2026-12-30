package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

// Phone access.
//
// The loopback listener is the desktop app and never changes. Turning phone
// access on adds listeners on this computer's private LAN addresses. They are
// served by a separate handler that only admits paired devices, so trust comes
// from the socket that accepted the connection, never from request headers.
//
// The token file is the single source of truth: it exists exactly while phone
// access is on, and its content is the secret every paired phone holds.

const (
	tokenName  = "phone-access-token"
	cookieName = "embedstock"
)

var tokenPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

type phoneAccess struct {
	file      string
	port      string
	app       http.Handler
	addresses func() []string // private IPv4 addresses, preferred first

	mu        sync.Mutex
	token     string
	server    *http.Server            // nil while phone access is off
	listeners map[string]net.Listener // by address
}

type accessStatus struct {
	Enabled bool     `json:"enabled"`
	Links   []string `json:"links"` // pairing links for the addresses being served
}

func openPhoneAccess(dir, port string, app http.Handler, addresses func() []string) (*phoneAccess, error) {
	a := &phoneAccess{file: filepath.Join(dir, tokenName), port: port, app: app, addresses: addresses}
	b, err := os.ReadFile(a.file)
	if os.IsNotExist(err) {
		return a, nil
	}
	if err != nil {
		return nil, err
	}
	a.token = strings.TrimSpace(string(b))
	if !tokenPattern.MatchString(a.token) {
		return nil, fmt.Errorf("手机访问配置已损坏。请删除 %s 后重新启动，再重新开启手机访问", a.file)
	}
	current := a.addresses()
	a.mu.Lock()
	a.start(current)
	a.mu.Unlock()
	return a, nil
}

func newServer(h http.Handler) *http.Server {
	return &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
}

// start and sync require a.mu. Their callers list the addresses beforehand:
// asking the OS takes tens of milliseconds on Windows, and every phone
// request waits for this lock.
func (a *phoneAccess) start(current []string) {
	a.server = newServer(a.paired(a.app))
	a.listeners = map[string]net.Listener{}
	a.sync(current)
}

// set turns phone access on with a fresh token, or off. Turning it off drops
// every phone connection at once and invalidates all pairings.
func (a *phoneAccess) set(on bool) error {
	var current []string
	if on {
		current = a.addresses()
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if on == (a.token != "") {
		return nil
	}
	if !on {
		if err := os.Remove(a.file); err != nil && !os.IsNotExist(err) {
			return err
		}
		a.token = ""
		a.stopLocked()
		return nil
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	token := hex.EncodeToString(b)
	// Rename so a crash cannot leave a truncated token behind.
	tmp := a.file + ".tmp"
	if err := os.WriteFile(tmp, []byte(token), 0600); err != nil {
		return err
	}
	if err := os.Rename(tmp, a.file); err != nil {
		os.Remove(tmp)
		return err
	}
	a.token = token
	a.start(current)
	return nil
}

// sync makes the listeners match the current private addresses, so phone
// access follows the computer across Wi-Fi reconnects and DHCP changes.
// It returns the addresses being served.
func (a *phoneAccess) sync(current []string) []string {
	if a.server == nil {
		return nil
	}
	for ip, l := range a.listeners {
		if !slices.Contains(current, ip) {
			l.Close()
			delete(a.listeners, ip)
		}
	}
	var serving []string
	for _, ip := range current {
		if a.listeners[ip] == nil {
			// Fails while another program owns the port on this address;
			// the next sync tries again.
			l, err := net.Listen("tcp4", net.JoinHostPort(ip, a.port))
			if err != nil {
				continue
			}
			a.listeners[ip] = l
			go func(server *http.Server) {
				server.Serve(l)
				a.mu.Lock()
				if a.listeners[ip] == l {
					delete(a.listeners, ip)
				}
				a.mu.Unlock()
			}(a.server)
		}
		serving = append(serving, ip)
	}
	return serving
}

func (a *phoneAccess) status() accessStatus {
	current := a.addresses()
	a.mu.Lock()
	defer a.mu.Unlock()
	s := accessStatus{Enabled: a.token != "", Links: []string{}}
	for _, ip := range a.sync(current) {
		s.Links = append(s.Links, "http://"+net.JoinHostPort(ip, a.port)+"/pair?token="+a.token)
	}
	return s
}

// Stop serving without revoking the saved pairing. Only set(false) revokes it.
func (a *phoneAccess) close() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.stopLocked()
}

func (a *phoneAccess) stopLocked() {
	// The server only knows a listener once its Serve call is running.
	if a.server != nil {
		for _, listener := range a.listeners {
			listener.Close()
		}
		a.server.Close()
		a.server, a.listeners = nil, nil
	}
}

func (a *phoneAccess) watch(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		current := a.addresses()
		a.mu.Lock()
		a.sync(current)
		a.mu.Unlock()
	}
}

// ServeHTTP is /api/access. It is registered on the loopback server only, so
// phone access can be managed from this computer and nowhere else.
func (a *phoneAccess) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	fail := func(status int, message string) {
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(map[string]string{"error": message})
	}
	switch r.Method {
	case http.MethodGet:
	case http.MethodPut:
		var p struct{ Enabled *bool }
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		d.DisallowUnknownFields()
		if strings.Split(r.Header.Get("Content-Type"), ";")[0] != "application/json" || d.Decode(&p) != nil || p.Enabled == nil {
			fail(http.StatusBadRequest, "invalid JSON")
			return
		}
		if err := a.set(*p.Enabled); err != nil {
			fail(http.StatusInternalServerError, "无法保存手机访问设置："+err.Error())
			return
		}
	default:
		w.Header().Set("Allow", "GET, PUT")
		fail(http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	json.NewEncoder(w).Encode(a.status())
}

// paired guards everything served to the LAN.
func (a *phoneAccess) paired(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A router that forwards the port from the internet shows up as a
		// public peer. A name instead of an address means DNS rebinding.
		remote, _, _ := net.SplitHostPort(r.RemoteAddr)
		if ip := net.ParseIP(remote); ip == nil || !ip.IsPrivate() {
			http.Error(w, "private network only", http.StatusForbidden)
			return
		}
		if ip := hostIP(r); ip == nil || !ip.IsPrivate() {
			http.Error(w, "invalid host", http.StatusForbidden)
			return
		}
		if !sameOrigin(w, r) {
			return
		}
		a.mu.Lock()
		token := a.token
		a.mu.Unlock()
		matches := func(candidate string) bool {
			return token != "" && subtle.ConstantTimeCompare([]byte(candidate), []byte(token)) == 1
		}
		if r.URL.Path == "/pair" {
			if r.Method != http.MethodGet || !matches(r.URL.Query().Get("token")) {
				page(w, http.StatusForbidden, "配对码已失效", "请在电脑的 EmbedStock 中打开“手机访问”，重新扫码。")
				return
			}
			w.Header().Set("Cache-Control", "no-store")
			http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, Path: "/", MaxAge: 365 * 24 * 3600, HttpOnly: true, SameSite: http.SameSiteLaxMode})
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if c, err := r.Cookie(cookieName); err != nil || !matches(c.Value) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.Header().Set("Cache-Control", "no-store")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(map[string]string{"error": "pairing required"})
				return
			}
			page(w, http.StatusUnauthorized, "这台设备还没有配对", "请在电脑的 EmbedStock 中打开“手机访问”，用这台设备扫描配对二维码。配对一次后，扫描收纳盒标签即可直接打开。")
			return
		}
		protect(w)
		next.ServeHTTP(w, r)
	})
}

func page(w http.ResponseWriter, status int, title, text string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	protect(w)
	w.WriteHeader(status)
	fmt.Fprintf(w, `<!doctype html><html lang="zh-CN"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>EmbedStock</title><body style="font:16px/1.7 system-ui,sans-serif;max-width:26em;margin:18vh auto;padding:0 24px"><h1 style="font-size:22px">%s</h1><p>%s</p>`, title, text)
}

// localOnly guards the loopback server. Only this computer can connect, so
// the checks keep other websites in its browser from reaching the app.
func localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ip := hostIP(r); !strings.EqualFold(hostname(r), "localhost") && (ip == nil || !ip.IsLoopback()) {
			http.Error(w, "invalid host", http.StatusForbidden)
			return
		}
		if !sameOrigin(w, r) {
			return
		}
		protect(w)
		next.ServeHTTP(w, r)
	})
}

func hostname(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.Host); err == nil {
		return host
	}
	return strings.Trim(r.Host, "[]")
}

func hostIP(r *http.Request) net.IP { return net.ParseIP(hostname(r)) }

func sameOrigin(w http.ResponseWriter, r *http.Request) bool {
	if origin := r.Header.Get("Origin"); origin != "" {
		u, err := url.Parse(origin)
		if err != nil || u.Scheme != "http" || !strings.EqualFold(u.Host, r.Host) {
			http.Error(w, "invalid origin", http.StatusForbidden)
			return false
		}
	}
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		http.Error(w, "cross-site request", http.StatusForbidden)
		return false
	}
	return true
}

func protect(w http.ResponseWriter) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
}

// lanAddresses lists this computer's RFC 1918 IPv4 addresses. The one used
// for the default route comes first: it is almost always the Wi-Fi or
// Ethernet network the phone shares, ahead of virtual adapters.
func lanAddresses() []string {
	preferred := ""
	// Connecting a UDP socket sends nothing. It only asks the OS for a route.
	if c, err := net.Dial("udp4", "192.0.2.1:9"); err == nil {
		preferred = c.LocalAddr().(*net.UDPAddr).IP.String()
		c.Close()
	}
	var out []string
	interfaces, _ := net.Interfaces()
	for _, i := range interfaces {
		if i.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, addr := range addrs {
			n, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip := n.IP.To4()
			if ip == nil || !ip.IsPrivate() {
				continue
			}
			if s := ip.String(); s == preferred {
				out = append([]string{s}, out...)
			} else {
				out = append(out, s)
			}
		}
	}
	return out
}
