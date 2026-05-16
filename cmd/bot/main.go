package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"

	"tg-quizlet/internal/bot"
	"tg-quizlet/internal/db"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file, reading from environment")
	}

	database, err := db.New()
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}

	if err := database.RunMigrations([]string{
		"migrations/001_init.sql",
		"migrations/002_seed.sql",
		"migrations/003_seed.sql",
	}); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	questions, err := database.LoadQuestions()
	if err != nil {
		log.Fatalf("load questions: %v", err)
	}
	log.Printf("loaded %d questions", len(questions))

	token := os.Getenv("TELEGRAM_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_TOKEN is not set")
	}

	b, err := bot.New(token, questions)
	if err != nil {
		log.Fatalf("create bot: %v", err)
	}

	log.Println("bot started")
	b.Run()
}
