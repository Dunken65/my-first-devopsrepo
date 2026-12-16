package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
)

type Item struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func main() {
	dsn := "host=" + env("DB_HOST", "db") + " port=" + env("DB_PORT", "5432") +
		" user=" + env("DB_USER", "app") + " password=" + os.Getenv("DB_PASSWORD") +
		" dbname=" + env("DB_NAME", "appdb") + " sslmode=disable connect_timeout=3"
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}
	log.Print("PostgreSQL connection ready")
	mux := http.NewServeMux()
	mux.HandleFunc("/api/items", func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.QueryContext(r.Context(), "SELECT id, name FROM items ORDER BY id")
		if err != nil {
			log.Print(err)
			http.Error(w, "Database query failed", 500)
			return
		}
		defer rows.Close()
		items := []Item{}
		for rows.Next() {
			var item Item
			if err := rows.Scan(&item.ID, &item.Name); err != nil {
				log.Print(err)
				http.Error(w, "Read failed", 500)
				return
			}
			items = append(items, item)
		}
		if err := rows.Err(); err != nil {
			log.Print(err)
			http.Error(w, "Read failed", 500)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(items); err != nil {
			log.Print(err)
		}
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.PingContext(r.Context()); err != nil {
			http.Error(w, "not ready", 503)
			return
		}
		w.Write([]byte("ok\n"))
	})
	// FileServer handles index.html and assets without a redirect loop at /.
	mux.Handle("/", http.FileServer(http.Dir(env("STATIC_DIR", "/app/static"))))
	addr := ":" + env("HTTP_PORT", "8080")
	server := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("listening on %s", addr)
	log.Fatal(server.ListenAndServe())
}
