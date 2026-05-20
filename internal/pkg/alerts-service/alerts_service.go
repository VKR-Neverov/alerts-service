package alertsservice

import (
	"context"
	"fmt"
	"github.com/fidesy-pay/alerts-service/internal/pkg/dto"
)

type (
	Service struct {
		bot Bot
	}

	Bot interface {
		SendMessage(ctx context.Context, message string) error
	}
)

func New(bot Bot) *Service {
	return &Service{
		bot: bot,
	}
}

func (s *Service) SendAlert(ctx context.Context, params dto.SendAlertParams) error {
	err := s.bot.SendMessage(ctx, params.Message)
	if err != nil {
		return fmt.Errorf("bot.SendMessage: %w", err)
	}

	return nil
}
