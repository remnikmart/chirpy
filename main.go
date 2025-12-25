package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/remnikmart/chirpy/server"
	"github.com/remnikmart/chirpy/state"
)

func main() {
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	platform := os.Getenv("PLATFORM")
	secret := os.Getenv("SECRET")
	polkaKey := os.Getenv("POLKA_KEY")

	db, err := state.NewState(dbURL)
	if err != nil {
		log.Fatal("can't initialize db connection: %w", err)
	}
	server := server.NewServer(140, 8080, secret, polkaKey, db, platform)
	server.Start()
}
