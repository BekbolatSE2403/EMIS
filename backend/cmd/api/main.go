package main

import (
	"context"
	"github.com/BekbolatSE2403/EMIS/backend/internal/emis"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	base := os.Getenv("EMIS_PUBLIC_ORIGIN")
	if base == "" {
		base = "http://localhost:3000"
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL required for integrated backend")
	}
	password := os.Getenv("EMIS_DEMO_PASSWORD")
	if len(password) < 15 {
		log.Fatal("EMIS_DEMO_PASSWORD must have at least 15 characters; synthetic demo")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, e := emis.OpenPostgres(ctx, dsn)
	if e != nil {
		log.Fatal("PostgreSQL startup failed (check local configuration)")
	}
	defer db.Close()
	app := emis.New(base)
	app.Seed("owner-a@example.test", password)
	app.Seed("owner-b@example.test", password)
	app.UsePostgres(db)
	srv := &http.Server{Addr: "127.0.0.1:8081", Handler: app, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	log.Println("EMIS integrated API on 127.0.0.1:8081; PostgreSQL snapshot adapter")
	log.Fatal(srv.ListenAndServe())
}
