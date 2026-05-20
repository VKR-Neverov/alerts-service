package telegrambot

import (
	"context"
	"github.com/fidesy-pay/alerts-service/internal/config"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const adminChatID int64 = 5809807431

type (
	Service struct {
		bot *tgbotapi.BotAPI
	}
)

func New() *Service {
	apiToken := config.Get(config.BotAPIKey).(string)

	bot, err := tgbotapi.NewBotAPI(apiToken)
	if err != nil {
		panic(err)
	}

	return &Service{
		bot: bot,
	}
}

func (s *Service) SendMessage(_ context.Context, message string) error {
	msg := tgbotapi.NewMessage(adminChatID, message)
	msg.ParseMode = "HTML"
	if _, err := s.bot.Send(msg); err != nil {
		return err
	}

	return nil
}
