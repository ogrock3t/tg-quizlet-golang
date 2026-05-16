package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"

	"tg-quizlet/internal/models"
)

type DB struct {
	conn *sql.DB
}

func New() (*DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(); err != nil {
		return nil, err
	}
	return &DB{conn: conn}, nil
}

func (d *DB) RunMigrations(paths []string) error {
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		if _, err := d.conn.Exec(string(data)); err != nil {
			return fmt.Errorf("exec %s: %w", path, err)
		}
	}
	return nil
}

func (d *DB) LoadQuestions() ([]models.Question, error) {
	rows, err := d.conn.Query(`SELECT id, text FROM questions ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var questions []models.Question
	for rows.Next() {
		var q models.Question
		if err := rows.Scan(&q.ID, &q.Text); err != nil {
			return nil, err
		}
		questions = append(questions, q)
	}

	for i := range questions {
		arows, err := d.conn.Query(
			`SELECT id, text, is_correct FROM answers WHERE question_id = $1`,
			questions[i].ID,
		)
		if err != nil {
			return nil, err
		}
		for arows.Next() {
			var a models.Answer
			if err := arows.Scan(&a.ID, &a.Text, &a.IsCorrect); err != nil {
				arows.Close()
				return nil, err
			}
			questions[i].Answers = append(questions[i].Answers, a)
		}
		arows.Close()
	}

	return questions, nil
}
