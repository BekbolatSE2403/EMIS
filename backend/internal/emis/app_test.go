package emis

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type client struct {
	a      *App
	cookie *http.Cookie
	csrf   string
}

func (c *client) req(method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Origin", c.a.origin)
	r.RemoteAddr = "127.0.0.1:9999"
	if c.cookie != nil {
		r.AddCookie(c.cookie)
	}
	r.Header.Set("X-CSRF-Token", c.csrf)
	w := httptest.NewRecorder()
	c.a.ServeHTTP(w, r)
	return w
}
func setup(t *testing.T) (*App, *client, *client) {
	a := New("http://127.0.0.1:8081")
	a.Seed("owner-a@example.test", "synthetic-password-123")
	a.Seed("owner-b@example.test", "synthetic-password-123")
	login := func(email string) *client {
		c := &client{a: a}
		w := c.req("POST", "/api/v1/auth/login", `{"Email":"`+email+`","Password":"synthetic-password-123"}`)
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		c.cookie = w.Result().Cookies()[0]
		var j map[string]string
		json.Unmarshal(w.Body.Bytes(), &j)
		c.csrf = j["csrf"]
		return c
	}
	return a, login("owner-a@example.test"), login("owner-b@example.test")
}
func ready(t *testing.T, c *client) string {
	t.Helper()
	for _, x := range [][3]string{{"PUT", "/api/v1/me/profile", `{"version":0,"fields":{"allergies":{"value":"Peanuts","public":true},"medications":{"value":"PRIVATE-SENTINEL","public":false}}}`}, {"POST", "/api/v1/me/profile/publication", `{"consent":true}`}} {
		w := c.req(x[0], x[1], x[2])
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	w := c.req("POST", "/api/v1/me/identifiers", "")
	var j map[string]string
	json.Unmarshal(w.Body.Bytes(), &j)
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	return strings.TrimPrefix(j["publicUrl"], c.a.base)
}
func TestPublicFiltering(t *testing.T) {
	_, c, _ := setup(t)
	p := ready(t, c)
	w := (&client{a: c.a}).req("GET", p, "")
	if w.Code != 200 || strings.Contains(w.Body.String(), "PRIVATE") || strings.Contains(w.Body.String(), "medications") || !strings.Contains(w.Body.String(), "Peanuts") {
		t.Fatal(w.Body.String())
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("cache")
	}
}
func TestOwnerIsolation(t *testing.T) {
	_, a, b := setup(t)
	ready(t, a)
	w := b.req("GET", "/api/v1/me/profile", "")
	if strings.Contains(w.Body.String(), "Peanuts") {
		t.Fatal("leak")
	}
	w = b.req("PUT", "/api/v1/me/profile", `{"version":0,"fields":{},"ownerId":"owner-a@example.test"}`)
	if w.Code != 400 {
		t.Fatal(w.Code)
	}
}
func TestAnonymousWriteDenied(t *testing.T) {
	a, _, _ := setup(t)
	if (&client{a: a}).req("PUT", "/api/v1/me/profile", "{}").Code != 401 {
		t.Fatal("write")
	}
}
func TestCSRFAndOrigin(t *testing.T) {
	_, c, _ := setup(t)
	c.csrf = "bad"
	if c.req("PUT", "/api/v1/me/profile", "{}").Code != 403 {
		t.Fatal("csrf")
	}
	r := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(`{}`))
	r.Header.Set("Origin", "https://evil.example")
	w := httptest.NewRecorder()
	c.a.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("origin")
	}
}
func TestRevocation(t *testing.T) {
	_, c, _ := setup(t)
	p := ready(t, c)
	c.req("DELETE", "/api/v1/me/identifiers", "")
	if c.req("GET", p, "").Code != 404 {
		t.Fatal("revoked")
	}
}
func TestRotation(t *testing.T) {
	_, c, _ := setup(t)
	p := ready(t, c)
	w := c.req("POST", "/api/v1/me/identifiers", "")
	if w.Code != 201 || c.req("GET", p, "").Code != 404 {
		t.Fatal("rotation")
	}
	if len(c.a.ids) != 1 {
		t.Fatal("multiple")
	}
}
func TestConsentAndVersion(t *testing.T) {
	_, c, _ := setup(t)
	ready(t, c)
	w := c.req("PUT", "/api/v1/me/profile", `{"version":0,"fields":{}}`)
	if w.Code != 409 {
		t.Fatal("version")
	}
	w = c.req("PUT", "/api/v1/me/profile", `{"version":2,"fields":{"allergies":{"value":"Changed","public":true}}}`)
	if w.Code != 422 {
		t.Fatal("consent")
	}
	w = c.req("PUT", "/api/v1/me/profile", `{"version":2,"consent":true,"fields":{"allergies":{"value":"Changed","public":true}}}`)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}
func TestEmptyAndWithdrawal(t *testing.T) {
	_, c, _ := setup(t)
	p := ready(t, c)
	w := c.req("PUT", "/api/v1/me/profile", `{"version":2,"fields":{}}`)
	if w.Code != 200 || c.req("GET", p, "").Code != 404 {
		t.Fatal("empty")
	}
}
func TestExpiryAndLogout(t *testing.T) {
	a, c, b := setup(t)
	start := time.Now()
	a.now = func() time.Time { return start.Add(16 * time.Minute) }
	if c.req("GET", "/api/v1/me/profile", "").Code != 401 {
		t.Fatal("expiry")
	}
	a.now = time.Now
	b.req("POST", "/api/v1/auth/logout", "")
	if b.req("GET", "/api/v1/me/profile", "").Code != 401 {
		t.Fatal("logout")
	}
}
func TestAbsoluteExpiry(t *testing.T) {
	a, c, _ := setup(t)
	s := a.sessions[digest(c.cookie.Value)]
	now := time.Now()
	s.Created = now.Add(-9 * time.Hour)
	s.Last = now
	a.sessions[digest(c.cookie.Value)] = s
	if c.req("GET", "/api/v1/me/profile", "").Code != 401 {
		t.Fatal("absolute")
	}
}
func TestAllVisibilityCombinations(t *testing.T) {
	a := New("http://127.0.0.1:8081")
	keys := []string{"allergies", "conditions", "medications", "warnings", "contact"}
	for mask := 0; mask < 32; mask++ {
		p := Profile{Fields: map[string]Field{}}
		expected := 0
		for i, k := range keys {
			on := mask&(1<<i) != 0
			p.Fields[k] = Field{fmt.Sprintf("value-%d", i), on}
			if on {
				expected++
			}
		}
		a.profiles["a"] = p
		got := public(p)
		if len(got) != expected {
			t.Fatal(mask)
		}
		for k := range got {
			if !p.Fields[k].Public {
				t.Fatal("private")
			}
		}
	}
}
func TestConcurrentRotation(t *testing.T) {
	_, c, _ := setup(t)
	ready(t, c)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := c.req("POST", "/api/v1/me/identifiers", "")
			if w.Code != 201 {
				t.Error(w.Code)
			}
		}()
	}
	wg.Wait()
	if len(c.a.ids) != 1 {
		t.Fatal("atomic")
	}
}
func TestPublicRateLimit(t *testing.T) {
	a := New("http://127.0.0.1:8081")
	c := &client{a: a}
	for i := 0; i < 60; i++ {
		if c.req("GET", "/api/v1/public/profiles/invalid", "").Code != 404 {
			t.Fatal(i)
		}
	}
	if c.req("GET", "/api/v1/public/profiles/invalid", "").Code != 429 {
		t.Fatal("limit")
	}
}
func TestPrivateDefaultAndForbiddenField(t *testing.T) {
	_, c, _ := setup(t)
	w := c.req("PUT", "/api/v1/me/profile", `{"version":0,"fields":{"medications":{"value":"private"}}}`)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	if len(public(c.a.profiles["owner-a@example.test"])) != 0 {
		t.Fatal("default")
	}
	w = c.req("PUT", "/api/v1/me/profile", `{"version":1,"fields":{"bloodType":{"value":"A+","public":true}}}`)
	if w.Code != 422 {
		t.Fatal("allowlist")
	}
}
func TestQRImage(t *testing.T) {
	a := New("http://127.0.0.1:8081")
	w := (&client{a: a}).req("GET", "/qr?t="+token(), "")
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/png" || !strings.HasPrefix(w.Body.String(), "\x89PNG") {
		t.Fatal("QR encoding")
	}
}
func TestWrongPassword(t *testing.T) {
	a := New("http://127.0.0.1:8081")
	a.Seed("a", "valid-password-123")
	w := (&client{a: a}).req("POST", "/api/v1/auth/login", `{"Email":"a","Password":"wrong"}`)
	if w.Code != 401 || len(a.sessions) != 0 {
		t.Fatal("bad login")
	}
}
func TestRecentAuthentication(t *testing.T) {
	a, c, _ := setup(t)
	ready(t, c)
	s := a.sessions[digest(c.cookie.Value)]
	s.Created = time.Now().Add(-6 * time.Minute)
	a.sessions[digest(c.cookie.Value)] = s
	if c.req("POST", "/api/v1/me/identifiers", "").Code != 403 {
		t.Fatal("recent auth")
	}
}
func TestPreviewMatchesAndWithdraw(t *testing.T) {
	_, c, _ := setup(t)
	path := ready(t, c)
	pub := c.req("GET", path, "")
	prev := c.req("POST", "/api/v1/me/profile/preview", "")
	var p, v struct {
		Fields map[string]string `json:"fields"`
	}
	json.Unmarshal(pub.Body.Bytes(), &p)
	json.Unmarshal(prev.Body.Bytes(), &v)
	if fmt.Sprint(p.Fields) != fmt.Sprint(v.Fields) {
		t.Fatal("preview")
	}
	c.req("DELETE", "/api/v1/me/profile/publication", "")
	if c.req("GET", path, "").Code != 404 {
		t.Fatal("withdraw")
	}
}
func TestContactPermission(t *testing.T) {
	_, c, _ := setup(t)
	w := c.req("PUT", "/api/v1/me/profile", `{"version":0,"fields":{"contact":{"value":"Fictional contact","public":true}}}`)
	if w.Code != 422 {
		t.Fatal("permission")
	}
	w = c.req("PUT", "/api/v1/me/profile", `{"version":0,"contactPermission":true,"fields":{"contact":{"value":"Fictional contact","public":true}}}`)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}
