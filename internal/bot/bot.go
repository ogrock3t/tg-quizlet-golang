package bot

import (
	"fmt"
	"math/rand"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"tg-quizlet/internal/models"
)

type session struct {
	questions []models.Question
	index     int
	correct   int
	lastMsgID int
}

type Bot struct {
	api       *tgbotapi.BotAPI
	questions []models.Question
	sessions  map[int64]*session
}

func New(token string, questions []models.Question) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}
	return &Bot{
		api:       api,
		questions: questions,
		sessions:  make(map[int64]*session),
	}, nil
}

func (b *Bot) Run() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := b.api.GetUpdatesChan(u)

	for update := range updates {
		if update.CallbackQuery != nil {
			b.handleCallback(update.CallbackQuery)
			continue
		}
		if update.Message == nil {
			continue
		}
		switch update.Message.Command() {
		case "start":
			b.handleStart(update.Message)
		case "stop":
			b.handleStop(update.Message)
		case "help":
			b.handleHelp(update.Message)
		}
	}
}

func (b *Bot) handleHelp(msg *tgbotapi.Message) {
	text := "Команды:\n" +
		"/start — начать викторину\n" +
		"/stop — завершить текущую сессию\n" +
		"/help — показать это сообщение"
	b.api.Send(tgbotapi.NewMessage(msg.Chat.ID, text))
}

func (b *Bot) handleStart(msg *tgbotapi.Message) {
	chatID := msg.Chat.ID

	shuffled := make([]models.Question, len(b.questions))
	copy(shuffled, b.questions)
	rand.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

	b.sessions[chatID] = &session{questions: shuffled}

	intro := tgbotapi.NewMessage(chatID,
		"Викторина по Второй мировой войне!\n"+
			fmt.Sprintf("Всего вопросов: %d\n\n", len(shuffled))+
			"Используй /stop чтобы завершить досрочно.",
	)
	b.api.Send(intro)

	b.sendQuestion(chatID)
}

func (b *Bot) handleStop(msg *tgbotapi.Message) {
	chatID := msg.Chat.ID
	s, ok := b.sessions[chatID]
	if !ok {
		b.api.Send(tgbotapi.NewMessage(chatID, "Нет активной сессии. Начни с /start"))
		return
	}
	b.finishSession(chatID, s)
}

func (b *Bot) handleCallback(cb *tgbotapi.CallbackQuery) {
	chatID := cb.Message.Chat.ID
	s, ok := b.sessions[chatID]
	if !ok {
		b.api.Request(tgbotapi.NewCallback(cb.ID, "Сессия не найдена. Начни с /start"))
		return
	}

	if cb.Message.MessageID != s.lastMsgID {
		b.api.Request(tgbotapi.NewCallback(cb.ID, ""))
		return
	}

	q := s.questions[s.index]
	var isCorrect bool
	var correctText string
	for _, a := range q.Answers {
		if a.IsCorrect {
			correctText = a.Text
		}
		if fmt.Sprintf("%d", a.ID) == cb.Data {
			isCorrect = a.IsCorrect
		}
	}

	var feedback string
	if isCorrect {
		s.correct++
		feedback = "✅ Правильно!"
	} else {
		feedback = fmt.Sprintf("❌ Неверно. Правильный ответ: %s", correctText)
	}

	edit := tgbotapi.NewEditMessageText(chatID, cb.Message.MessageID,
		fmt.Sprintf("%s\n\n%s\n\nСчёт: %d/%d", q.Text, feedback, s.correct, s.index+1),
	)
	b.api.Send(edit)
	b.api.Request(tgbotapi.NewCallback(cb.ID, ""))

	s.index++
	if s.index >= len(s.questions) {
		b.finishSession(chatID, s)
		return
	}
	b.sendQuestion(chatID)
}

func (b *Bot) sendQuestion(chatID int64) {
	s := b.sessions[chatID]
	q := s.questions[s.index]

	answers := make([]models.Answer, len(q.Answers))
	copy(answers, q.Answers)
	rand.Shuffle(len(answers), func(i, j int) { answers[i], answers[j] = answers[j], answers[i] })

	var rows [][]tgbotapi.InlineKeyboardButton
	for _, a := range answers {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData(a.Text, fmt.Sprintf("%d", a.ID)),
		))
	}

	text := fmt.Sprintf("Вопрос %d/%d\n\n%s", s.index+1, len(s.questions), q.Text)
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)

	sent, err := b.api.Send(msg)
	if err == nil {
		s.lastMsgID = sent.MessageID
	}
}

func (b *Bot) finishSession(chatID int64, s *session) {
	total := s.index
	text := fmt.Sprintf(
		"Викторина завершена!\n\nПравильных ответов: %d/%d",
		s.correct, total,
	)
	if total > 0 {
		pct := float64(s.correct) / float64(total) * 100
		text += fmt.Sprintf(" (%.0f%%)", pct)
	}
	text += "\n\nНачать заново: /start"

	b.api.Send(tgbotapi.NewMessage(chatID, text))
	delete(b.sessions, chatID)
}
