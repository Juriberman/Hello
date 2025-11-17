package main

import (
	"errors"
	"log"
	"os"

	"github.com/mairuu/sa-backend/internal/database"
	"github.com/mairuu/sa-backend/internal/models"
)

func main() {
	if err := os.Mkdir("run", 0766); err != nil && !errors.Is(err, os.ErrExist) {
		log.Fatal(err)
	}

	db, err := database.Connect("run/test.db", models.AllDBModels)
	if err != nil {
		log.Fatalf("failed to connect database: %v\n", err)
	}

	database.Seed(db)
}
