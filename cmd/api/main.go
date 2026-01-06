package main

import (
	"log"
	"net/http"
	"strconv"
	"github.com/joho/godotenv"
	"go_pupuk/pkg/config"
)

func main() {
	// 1. Bootstrap Config
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found!")
	}
	cfg := config.NewConfiguration()

	// 2. Bootstrap Database
	db := initiationDatabase(cfg)
	defer db.Close()

	// 3. Bootstrap Layers (Dependency Injection)
	router := initiationRouter(db, cfg)

	// 4. Start Server
	appCfg := cfg.ReadApplicationConfiguration()
	log.Printf("Server starting on port %d...", appCfg.Port)
	if err := http.ListenAndServe(":"+strconv.Itoa(appCfg.Port), router); err != nil {
		log.Fatal("Server failed:", err)
	}
}