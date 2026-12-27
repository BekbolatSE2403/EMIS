// Local synthetic-data PA2 experiment. In-memory adapter; not the production backend.
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	qrcode "github.com/skip2/go-qrcode"
	"golang.org/x/crypto/argon2"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type Field struct {
	Value  string `json:"value"`
	Public bool   `json:"public"`
}
type Profile struct {
	Version   int              `json:"version"`
	Fields    map[string]Field `json:"fields"`
	Published bool             `json:"published"`
}
type Session struct {
	Owner, CSRF   string
	Created, Last time.Time
}
type Credential struct{ Salt, Hash []byte }
type App struct {
	mu           sync.Mutex
	profiles     map[string]Profile
	sessions     map[[32]byte]Session
	ids          map[[32]byte]string
	users        map[string]Credential
	now          func() time.Time
	base, origin string
	limits       map[string]bucket
}
type bucket struct {
	Start time.Time
	Count int
}

var allowed = map[string]bool{"allergies": true, "conditions": true, "medications": true, "warnings": true, "contact": true}

func token() string {
	b := make([]byte, 32)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
func digest(s string) [32]byte { return sha256.Sum256([]byte(s)) }
func New(base string) *App {
	a := &App{profiles: map[string]Profile{}, sessions: map[[32]byte]Session{}, ids: map[[32]byte]string{}, users: map[string]Credential{}, now: time.Now, base: base, origin: base, limits: map[string]bucket{}}
	return a
}
func (a *App) Seed(owner, password string) {
	salt := make([]byte, 16)
	rand.Read(salt)
	a.users[owner] = Credential{salt, argon2.IDKey([]byte(password), salt, 2, 19456, 1, 32)}
}
func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, n int, s string) { reply(w, n, map[string]string{"error": s}) }
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 16384)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil {
		fail(w, 400, "invalid request")
		return false
	}
	var extra any
	if dec.Decode(&extra) != io.EOF {
		fail(w, 400, "invalid request")
		return false
	}
	return true
}
func (a *App) revoke(owner string) {
	for k, v := range a.ids {
		if v == owner {
			delete(a.ids, k)
		}
	}
}
func public(p Profile) map[string]string {
	m := map[string]string{}
	for k, v := range p.Fields {
		if allowed[k] && v.Public && v.Value != "" {
			m[k] = v.Value
		}
	}
	return m
}
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
	if r.URL.Path == "/qr" && r.Method == "GET" {
		t := r.URL.Query().Get("t")
		raw, e := base64.RawURLEncoding.DecodeString(t)
		if e != nil || len(raw) != 32 {
			fail(w, 400, "invalid token")
			return
		}
		png, e := qrcode.Encode(a.base+"/#public="+t, qrcode.Medium, 256)
		if e != nil {
			fail(w, 500, "QR error")
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Write(png)
		return
	}
	if r.URL.Path == "/" && r.Method == "GET" {
		b, e := os.ReadFile("index.html")
		if e != nil {
			fail(w, 500, "UI unavailable")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(b)
		return
	}
	if r.URL.Path == "/app.js" && r.Method == "GET" {
		b, e := os.ReadFile("app.js")
		if e != nil {
			fail(w, 500, "UI unavailable")
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write(b)
		return
	}
	if r.URL.Path == "/api/v1/health/live" && r.Method == "GET" {
		reply(w, 200, map[string]string{"status": "ok", "service": "EMIS PA2 PoC", "version": "0.1"})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	if r.URL.Path == "/api/v1/auth/login" && r.Method == "POST" {
		if r.Header.Get("Origin") != a.origin {
			fail(w, 403, "origin denied")
			return
		}
		key := "login:" + strings.Split(r.RemoteAddr, ":")[0]
		b := a.limits[key]
		if now.Sub(b.Start) >= 15*time.Minute {
			b = bucket{Start: now}
		}
		b.Count++
		a.limits[key] = b
		if b.Count > 10 {
			fail(w, 429, "rate limited")
			return
		}
		var q struct{ Email, Password string }
		if !decode(w, r, &q) {
			return
		}
		q.Email = strings.ToLower(q.Email)
		c, ok := a.users[q.Email]
		if !ok {
			c = Credential{make([]byte, 16), make([]byte, 32)}
		}
		h := argon2.IDKey([]byte(q.Password), c.Salt, 2, 19456, 1, 32)
		if subtle.ConstantTimeCompare(h, c.Hash) != 1 || !ok {
			fail(w, 401, "invalid credentials")
			return
		}
		sid, csrf := token(), token()
		a.sessions[digest(sid)] = Session{q.Email, csrf, now, now}
		http.SetCookie(w, &http.Cookie{Name: "EMISSESSION", Value: sid, Path: "/", HttpOnly: true, Secure: strings.HasPrefix(a.base, "https:"), SameSite: http.SameSiteLaxMode})
		reply(w, 200, map[string]string{"csrf": csrf})
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/v1/public/profiles/") && r.Method == "GET" {
		key := "public:" + strings.Split(r.RemoteAddr, ":")[0]
		b := a.limits[key]
		if now.Sub(b.Start) >= time.Minute {
			b = bucket{Start: now}
		}
		b.Count++
		a.limits[key] = b
		if b.Count > 60 {
			fail(w, 429, "rate limited")
			return
		}
		t := strings.TrimPrefix(r.URL.Path, "/api/v1/public/profiles/")
		raw, e := base64.RawURLEncoding.DecodeString(t)
		owner, ok := a.ids[digest(t)]
		p := a.profiles[owner]
		if e != nil || len(raw) != 32 || !ok || !p.Published {
			fail(w, 404, "not found")
			return
		}
		reply(w, 200, map[string]any{"fields": public(p), "notice": "Self-reported; not medically verified."})
		return
	}
	ck, e := r.Cookie("EMISSESSION")
	if e != nil {
		fail(w, 401, "authentication required")
		return
	}
	k := digest(ck.Value)
	s, ok := a.sessions[k]
	if !ok || now.Sub(s.Last) >= 15*time.Minute || now.Sub(s.Created) >= 8*time.Hour {
		delete(a.sessions, k)
		fail(w, 401, "session expired")
		return
	}
	if r.Method != "GET" {
		if r.Header.Get("Origin") != a.origin || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(s.CSRF)) != 1 {
			fail(w, 403, "csrf denied")
			return
		}
	}
	s.Last = now
	a.sessions[k] = s
	owner := s.Owner
	p, exists := a.profiles[owner]
	switch r.Method + " " + r.URL.Path {
	case "POST /api/v1/auth/logout":
		delete(a.sessions, k)
		http.SetCookie(w, &http.Cookie{Name: "EMISSESSION", Value: "", MaxAge: -1, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode})
		reply(w, 200, map[string]bool{"ok": true})
	case "GET /api/v1/me/profile":
		if !exists {
			p = Profile{Fields: map[string]Field{}}
		}
		reply(w, 200, p)
	case "PUT /api/v1/me/profile":
		var q struct {
			Version           int              `json:"version"`
			Fields            map[string]Field `json:"fields"`
			Consent           bool             `json:"consent"`
			ContactPermission bool             `json:"contactPermission"`
		}
		if !decode(w, r, &q) {
			return
		}
		if q.Version != p.Version {
			fail(w, 409, "version conflict")
			return
		}
		if len(q.Fields) > 5 {
			fail(w, 422, "field limit")
			return
		}
		for n, f := range q.Fields {
			if !allowed[n] || len(f.Value) > 500 {
				fail(w, 422, "field not permitted or too long")
				return
			}
		}
		if f, ok := q.Fields["contact"]; ok && f.Public && f.Value != "" && !q.ContactPermission {
			fail(w, 422, "contact sharing permission required")
			return
		}
		next := Profile{p.Version + 1, q.Fields, p.Published}
		old, new := public(p), public(next)
		changed := false
		for n, v := range new {
			if old[n] != v {
				changed = true
			}
		}
		if p.Published && changed && !q.Consent {
			fail(w, 422, "renew consent")
			return
		}
		if len(new) == 0 {
			next.Published = false
			a.revoke(owner)
		}
		a.profiles[owner] = next
		reply(w, 200, next)
	case "POST /api/v1/me/profile/preview":
		reply(w, 200, map[string]any{"fields": public(p)})
	case "POST /api/v1/me/profile/publication":
		if now.Sub(s.Created) > 5*time.Minute {
			fail(w, 403, "recent login required")
			return
		}
		var q struct {
			Consent bool `json:"consent"`
		}
		if !decode(w, r, &q) {
			return
		}
		if !q.Consent || len(public(p)) == 0 {
			fail(w, 422, "consent and fields required")
			return
		}
		p.Published = true
		p.Version++
		a.profiles[owner] = p
		reply(w, 200, p)
	case "DELETE /api/v1/me/profile/publication":
		p.Published = false
		p.Version++
		a.profiles[owner] = p
		a.revoke(owner)
		reply(w, 200, map[string]bool{"ok": true})
	case "POST /api/v1/me/identifiers":
		if !p.Published {
			fail(w, 422, "publish first")
			return
		}
		if now.Sub(s.Created) > 5*time.Minute {
			fail(w, 403, "recent login required")
			return
		}
		a.revoke(owner)
		t := token()
		a.ids[digest(t)] = owner
		reply(w, 201, map[string]string{"publicUrl": a.base + "/api/v1/public/profiles/" + t, "pageUrl": a.base + "/#public=" + t})
	case "DELETE /api/v1/me/identifiers":
		a.revoke(owner)
		reply(w, 200, map[string]bool{"ok": true})
	default:
		fail(w, 404, "not found")
	}
}
func main() {
	password := os.Getenv("EMIS_DEMO_PASSWORD")
	if len(password) < 15 {
		log.Fatal("Set EMIS_DEMO_PASSWORD (at least 15 characters); synthetic local demo only")
	}
	a := New("http://127.0.0.1:8081")
	a.Seed("owner-a@example.test", password)
	a.Seed("owner-b@example.test", password)
	fmt.Println("Synthetic local demo: http://127.0.0.1:8081 (in-memory, resets on exit)")
	srv := &http.Server{Addr: "127.0.0.1:8081", Handler: a, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
