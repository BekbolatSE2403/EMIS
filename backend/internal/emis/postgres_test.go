package emis

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPostgresPersistenceAndRevocation(t *testing.T) {
	dsn := os.Getenv("EMIS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set EMIS_TEST_DATABASE_URL for isolated PostgreSQL integration")
	}
	ctx := context.Background()
	admin, e := OpenPostgres(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer admin.Close()
	schema := fmt.Sprintf("pa2_test_%d", time.Now().UnixNano())
	if _, e = admin.pool.Exec(ctx, "CREATE SCHEMA "+schema); e != nil {
		t.Fatal(e)
	}
	defer admin.pool.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
	u, _ := url.Parse(dsn)
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, e := OpenPostgres(ctx, u.String())
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	a, c, _ := setup(t)
	a.UsePostgres(db)
	path := ready(t, c)
	w := c.req("GET", path, "")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	b := New(a.base)
	b.UsePostgres(db)
	fresh := &client{a: b, cookie: c.cookie, csrf: c.csrf}
	w = fresh.req("GET", path, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Peanuts") {
		t.Fatal("restart persistence", w.Code, w.Body.String())
	}
	w = fresh.req("GET", "/api/v1/me/profile", "")
	if w.Code != 200 {
		t.Fatal("session persistence", w.Code)
	}
	w = fresh.req("DELETE", "/api/v1/me/identifiers", "")
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	if c.req("GET", path, "").Code != 404 {
		t.Fatal("revocation not persisted")
	}
	var raw []byte
	if e = db.pool.QueryRow(ctx, "SELECT document FROM emis_pa2_state WHERE id=1").Scan(&raw); e != nil {
		t.Fatal(e)
	}
	for _, secret := range []string{c.cookie.Value, c.csrf, "synthetic-password-123"} {
		if bytes.Contains(raw, []byte(secret)) {
			t.Fatal("raw credential stored")
		}
	}
	if c.req("GET", "/api/v1/health/ready", "").Code != 200 {
		t.Fatal("readiness")
	}
}
func TestTargetSchemaConstraints(t *testing.T) {
	dsn := os.Getenv("EMIS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("database required")
	}
	ctx := context.Background()
	admin, e := OpenPostgres(ctx, dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer admin.Close()
	schema := fmt.Sprintf("pa2_schema_%d", time.Now().UnixNano())
	if _, e = admin.pool.Exec(ctx, "CREATE SCHEMA "+schema); e != nil {
		t.Fatal(e)
	}
	defer admin.pool.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
	u, _ := url.Parse(dsn)
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, e := OpenPostgres(ctx, u.String())
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	ddl, e := os.ReadFile("../../../docs/pa2/migrations/001_target_schema.sql")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.pool.Exec(ctx, string(ddl)); e != nil {
		t.Fatal(e)
	}
	_, e = db.pool.Exec(ctx, `INSERT INTO users(id,email,password_hash,status) VALUES('00000000-0000-4000-8000-000000000001','Owner@Example.test','hash','active')`)
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.pool.Exec(ctx, `INSERT INTO users(id,email,password_hash,status) VALUES('00000000-0000-4000-8000-000000000002','owner@example.test','hash','active')`)
	if e == nil {
		t.Fatal("case-insensitive uniqueness missing")
	}
	_, e = db.pool.Exec(ctx, `INSERT INTO medical_profiles(id,user_id) VALUES('00000000-0000-4000-8000-000000000003','00000000-0000-4000-8000-000000000001')`)
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.pool.Exec(ctx, `INSERT INTO public_identifiers(id,profile_id,token_hash) VALUES('00000000-0000-4000-8000-000000000004','00000000-0000-4000-8000-000000000003',decode(repeat('01',32),'hex'))`)
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.pool.Exec(ctx, `INSERT INTO public_identifiers(id,profile_id,token_hash) VALUES('00000000-0000-4000-8000-000000000005','00000000-0000-4000-8000-000000000003',decode(repeat('02',32),'hex'))`)
	if e == nil {
		t.Fatal("active link uniqueness missing")
	}
	t.Log("Nine-table target DDL executed; email and active-link constraints verified")
}
