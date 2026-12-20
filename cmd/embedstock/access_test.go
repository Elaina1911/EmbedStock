package main

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	_, port, _ := net.SplitHostPort(l.Addr().String())
	return port
}

// Tests stand in for LAN addresses with loopback aliases, so they never open
// a socket that other machines can reach.
func testAccess(t *testing.T, dir string, addresses *[]string) *phoneAccess {
	t.Helper()
	app := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	a, err := openPhoneAccess(dir, freePort(t), app, func() []string { return *addresses })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.set(false) })
	return a
}

func TestPairing(t *testing.T) {
	a := testAccess(t, t.TempDir(), &[]string{})
	if err := a.set(true); err != nil {
		t.Fatal(err)
	}
	token := a.token
	h := a.paired(a.app)
	type request struct {
		method, path, cookie, remote, host, origin, site string
	}
	send := func(q request) *httptest.ResponseRecorder {
		t.Helper()
		if q.method == "" {
			q.method = "GET"
		}
		if q.host == "" {
			q.host = "192.168.1.10:8080"
		}
		r := httptest.NewRequest(q.method, "http://"+q.host+q.path, nil)
		r.RemoteAddr = "192.168.1.20:50000"
		if q.remote != "" {
			r.RemoteAddr = q.remote
		}
		if q.cookie != "" {
			r.AddCookie(&http.Cookie{Name: cookieName, Value: q.cookie})
		}
		r.Header.Set("Origin", q.origin)
		r.Header.Set("Sec-Fetch-Site", q.site)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, c := range []struct {
		request
		want int
	}{
		{request{path: "/"}, 401},
		{request{path: "/api/search"}, 401},
		{request{path: "/", cookie: "wrong"}, 401},
		{request{path: "/pair"}, 403},
		{request{path: "/pair?token=" + strings.Repeat("0", 32)}, 403},
		{request{method: "POST", path: "/pair?token=" + token}, 403},
		{request{path: "/", cookie: token}, 204},
		{request{method: "POST", path: "/api/batch", cookie: token, origin: "http://192.168.1.10:8080", site: "same-origin"}, 204},
		{request{path: "/", cookie: token, remote: "203.0.113.5:50000"}, 403},
		{request{path: "/", cookie: token, remote: "127.0.0.1:50000"}, 403},
		{request{path: "/", cookie: token, host: "rebind.example:8080"}, 403},
		{request{path: "/", cookie: token, host: "8.8.8.8:8080"}, 403},
		{request{method: "POST", path: "/api/batch", cookie: token, origin: "http://evil.example"}, 403},
		{request{path: "/", cookie: token, site: "cross-site"}, 403},
		{request{path: "/pair?token=" + token, remote: "203.0.113.5:50000"}, 403},
	} {
		if w := send(c.request); w.Code != c.want {
			t.Errorf("%+v got %d want %d", c.request, w.Code, c.want)
		}
	}
	if w := send(request{path: "/api/search"}); !strings.Contains(w.Body.String(), `"pairing required"`) {
		t.Errorf("API clients need a JSON error, got %q", w.Body)
	}
	if w := send(request{path: "/"}); !strings.Contains(w.Body.String(), "配对") || strings.Contains(w.Body.String(), token) {
		t.Errorf("unexpected pairing page %q", w.Body)
	}

	w := send(request{path: "/pair?token=" + token})
	cookies := w.Result().Cookies()
	if w.Code != 303 || w.Header().Get("Location") != "/" || len(cookies) != 1 {
		t.Fatalf("pairing got %d %v", w.Code, w.Header())
	}
	if c := cookies[0]; c.Value != token || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.MaxAge <= 0 {
		t.Fatalf("unexpected cookie %+v", c)
	}

	// Turning access off revokes every phone, including one that sends an
	// empty cookie against the now empty token.
	if err := a.set(false); err != nil {
		t.Fatal(err)
	}
	for _, cookie := range []string{token, ""} {
		r := httptest.NewRequest("GET", "http://192.168.1.10:8080/", nil)
		r.RemoteAddr = "192.168.1.20:50000"
		r.Header.Set("Cookie", cookieName+"="+cookie)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 401 {
			t.Errorf("cookie %q got %d after access was turned off", cookie, w.Code)
		}
	}
	if w := send(request{path: "/pair?token="}); w.Code != 403 {
		t.Errorf("empty token paired while off: %d", w.Code)
	}
	if err := a.set(true); err != nil {
		t.Fatal(err)
	}
	if a.token == token {
		t.Fatal("token reused")
	}
	if w := send(request{path: "/", cookie: token}); w.Code != 401 {
		t.Errorf("old pairing survived: %d", w.Code)
	}
}

func TestAccessPersists(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, tokenName)
	none := []string{}
	a := testAccess(t, dir, &none)
	if s := a.status(); s.Enabled || len(s.Links) != 0 {
		t.Fatalf("on by default: %+v", s)
	}
	if err := a.set(true); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(file)
	if err != nil || !tokenPattern.Match(saved) || string(saved) != a.token {
		t.Fatalf("%q %v", saved, err)
	}
	if err = a.set(true); err != nil || string(saved) != a.token {
		t.Fatal("turning on twice changed the token", err)
	}
	again := testAccess(t, dir, &none)
	if again.token != a.token || !again.status().Enabled {
		t.Fatal("pairing lost on restart")
	}
	if err = again.set(false); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("token left behind", err)
	}
	if testAccess(t, dir, &none).status().Enabled {
		t.Fatal("still on after restart")
	}
	if err = os.WriteFile(file, []byte("short"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = openPhoneAccess(dir, "0", nil, nil); err == nil {
		t.Fatal("accepted a damaged token")
	}
}

func TestPhoneListenersFollowAddresses(t *testing.T) {
	addresses := []string{"127.0.0.2"}
	a := testAccess(t, t.TempDir(), &addresses)
	reachable := func(ip string) bool {
		c, err := net.DialTimeout("tcp4", net.JoinHostPort(ip, a.port), time.Second)
		if err != nil {
			return false
		}
		c.Close()
		return true
	}
	links := func() string { return strings.Join(a.status().Links, " ") }
	if reachable("127.0.0.2") {
		t.Fatal("listening before access was turned on")
	}
	if err := a.set(true); err != nil {
		t.Fatal(err)
	}
	if want := "http://127.0.0.2:" + a.port + "/pair?token=" + a.token; links() != want || !reachable("127.0.0.2") {
		t.Fatalf("got %q want %q", links(), want)
	}
	// The phone handler answers there, and it refuses a loopback peer.
	response, err := http.Get("http://127.0.0.2:" + a.port + "/")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 403 {
		t.Fatalf("got %d from the phone listener", response.StatusCode)
	}

	// The address changes. A port owned by another program is skipped until
	// it is released.
	other, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.3", a.port))
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	addresses = []string{"127.0.0.3", "127.0.0.4"}
	if got := links(); !strings.HasPrefix(got, "http://127.0.0.4:") || strings.Contains(got, " ") || reachable("127.0.0.2") {
		t.Fatalf("got %q", got)
	}
	other.Close()
	if got := links(); !strings.HasPrefix(got, "http://127.0.0.3:") || !strings.Contains(got, " http://127.0.0.4:") {
		t.Fatalf("got %q", got)
	}

	if err = a.set(false); err != nil {
		t.Fatal(err)
	}
	if links() != "" || reachable("127.0.0.3") || reachable("127.0.0.4") {
		t.Fatal("still listening after access was turned off")
	}
}

func TestAccessAPI(t *testing.T) {
	a := testAccess(t, t.TempDir(), &[]string{})
	call := func(method, contentType, body string) (int, accessStatus) {
		t.Helper()
		r := httptest.NewRequest(method, "http://127.0.0.1:8080/api/access", strings.NewReader(body))
		r.Header.Set("Content-Type", contentType)
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		var s accessStatus
		if w.Code == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &s); err != nil || s.Links == nil {
				t.Fatalf("%q %v", w.Body, err)
			}
		}
		return w.Code, s
	}
	if code, s := call("GET", "", ""); code != 200 || s.Enabled {
		t.Fatal(code, s)
	}
	for _, c := range [][2]string{
		{"text/plain", `{"enabled":true}`},
		{"application/json", `{}`},
		{"application/json", `{"enabled":"yes"}`},
		{"application/json", `{"enabled":true,"token":"chosen"}`},
	} {
		if code, _ := call("PUT", c[0], c[1]); code != 400 {
			t.Errorf("%v got %d", c, code)
		}
	}
	if code, _ := call("POST", "application/json", `{"enabled":true}`); code != 405 || a.status().Enabled {
		t.Fatal(code)
	}
	if code, s := call("PUT", "application/json; charset=utf-8", `{"enabled":true}`); code != 200 || !s.Enabled {
		t.Fatal(code, s)
	}
	if code, s := call("PUT", "application/json", `{"enabled":false}`); code != 200 || s.Enabled {
		t.Fatal(code, s)
	}
}
