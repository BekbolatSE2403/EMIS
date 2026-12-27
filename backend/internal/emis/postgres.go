package emis

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"net/http/httptest"
	"time"
)

// PGStore is a transactional snapshot adapter for the PA2 vertical slice.
// It is isolated from the final nine-table schema; use only synthetic data.
// Advisory transaction locking serializes state across backend instances.
type PGStore struct{ pool *pgxpool.Pool }
type persisted struct {
	Profiles map[string]Profile
	Sessions map[string]Session
	IDs      map[string]string
	Users    map[string]Credential
}

func OpenPostgres(ctx context.Context, url string) (*PGStore, error) {
	cfg, e := pgxpool.ParseConfig(url)
	if e != nil {
		return nil, e
	}
	cfg.MaxConns = 1
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	p, e := pgxpool.NewWithConfig(ctx, cfg)
	if e != nil {
		return nil, e
	}
	if e = p.Ping(ctx); e != nil {
		p.Close()
		return nil, e
	}
	schema := cfg.ConnConfig.RuntimeParams["search_path"]
	if schema == "" {
		schema = "public"
	}
	{
		if _, e = p.Exec(ctx, "SELECT set_config('search_path',$1,false)", schema); e != nil {
			p.Close()
			return nil, e
		}
	}
	_, e = p.Exec(ctx, `CREATE TABLE IF NOT EXISTS emis_pa2_state (id integer PRIMARY KEY CHECK(id=1), document jsonb NOT NULL, updated_at timestamptz NOT NULL DEFAULT now())`)
	if e != nil {
		p.Close()
		return nil, e
	}
	return &PGStore{p}, nil
}
func (p *PGStore) Close() { p.pool.Close() }
func (a *App) snapshot() ([]byte, error) {
	s := persisted{a.profiles, map[string]Session{}, map[string]string{}, a.users}
	for k, v := range a.sessions {
		s.Sessions[hex.EncodeToString(k[:])] = v
	}
	for k, v := range a.ids {
		s.IDs[hex.EncodeToString(k[:])] = v
	}
	return json.Marshal(s)
}
func (a *App) restore(b []byte) error {
	if len(b) == 0 {
		return nil
	}
	var s persisted
	if e := json.Unmarshal(b, &s); e != nil {
		return e
	}
	a.profiles = s.Profiles
	a.users = s.Users
	a.sessions = map[[32]byte]Session{}
	a.ids = map[[32]byte]string{}
	for k, v := range s.Sessions {
		raw, e := hex.DecodeString(k)
		if e != nil || len(raw) != 32 {
			continue
		}
		var h [32]byte
		copy(h[:], raw)
		a.sessions[h] = v
	}
	for k, v := range s.IDs {
		raw, e := hex.DecodeString(k)
		if e != nil || len(raw) != 32 {
			continue
		}
		var h [32]byte
		copy(h[:], raw)
		a.ids[h] = v
	}
	return nil
}
func (a *App) UsePostgres(s *PGStore) { a.store = s }
func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/api/v1/health/ready" {
		if a.store == nil {
			fail(w, 503, "database required")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if a.store.pool.Ping(ctx) != nil {
			fail(w, 503, "database unavailable")
			return
		}
		reply(w, 200, map[string]string{"status": "ready", "storage": "PostgreSQL"})
		return
	}
	if a.store == nil || r.URL.Path == "/api/v1/health/live" || r.URL.Path == "/qr" {
		a.serveHTTP(w, r)
		return
	}
	a.requestMu.Lock()
	defer a.requestMu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	tx, e := a.store.pool.Begin(ctx)
	if e != nil {
		log.Printf("database begin failed: %v", e)
		fail(w, 503, "database unavailable")
		return
	}
	defer tx.Rollback(ctx)
	if _, e = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(21901227)`); e != nil {
		log.Printf("database lock failed: %v", e)
		fail(w, 503, "database unavailable")
		return
	}
	rows, e := tx.Query(ctx, `SELECT document FROM emis_pa2_state WHERE id=1`)
	if e != nil {
		log.Printf("database begin failed: %v", e)
		fail(w, 503, "database unavailable")
		return
	}
	var old []byte
	if rows.Next() {
		e = rows.Scan(&old)
	}
	rows.Close()
	if e != nil || rows.Err() != nil || a.restore(old) != nil {
		fail(w, 503, "state unavailable")
		return
	}
	captured := httptest.NewRecorder()
	a.serveHTTP(captured, r)
	b, e := a.snapshot()
	if e == nil {
		_, e = tx.Exec(ctx, `INSERT INTO emis_pa2_state(id,document) VALUES(1,$1::jsonb) ON CONFLICT(id) DO UPDATE SET document=EXCLUDED.document,updated_at=now()`, string(b))
	}
	if e == nil {
		e = tx.Commit(ctx)
	}
	if e != nil {
		fail(w, 503, "persistence failed")
		return
	}
	for k, vs := range captured.Header() {
		for _, v := range vs {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(captured.Code)
	_, _ = bytes.NewBuffer(captured.Body.Bytes()).WriteTo(w)
}
