package models

type Answer struct {
	ID        int
	Text      string
	IsCorrect bool
}

type Question struct {
	ID      int
	Text    string
	Answers []Answer
}
