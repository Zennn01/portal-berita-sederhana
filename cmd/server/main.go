package main

import (
	"log"
	"os"

	"jangkar-news/config"
	"jangkar-news/internal/routes"
)

func main() {
	db, err := config.ConnectDatabase()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Database connected successfully")
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	if err := routes.SetupRouter(db).Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
