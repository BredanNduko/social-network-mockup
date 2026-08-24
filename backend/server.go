package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/auth"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/db/sqlite"
	"learn.zone01kisumu.ke/git/mnyawade/social-network/backend/pkg/router"
)

func main() {
	port := getenv("PORT", "8080")
	dbPath := getenv("DB_PATH", "./social_network.db")
	secret := getenv("SESSION_SECRET", "development-secret-change-me")
	database, err := sqlite.Open(dbPath, filepath.Join("pkg", "db", "migrations", "sqlite"))
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()
	sessions := auth.NewSessionManager(database.DB, secret)
	log.Printf("social network listening on :%s", port)
	if err := http.ListenAndServe(":"+port, router.New(database.DB, sessions)); err != nil {
		log.Fatal(err)
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
