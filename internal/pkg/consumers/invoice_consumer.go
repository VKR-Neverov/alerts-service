package consumers

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/fidesy-pay/alerts-service/internal/pkg/dto"
	"github.com/fidesy-pay/alerts-service/internal/pkg/model"
	invoices_service "github.com/fidesy-pay/alerts-service/pkg/invoices-service"
)

type (
	InvoiceConsumer struct {
		alertsService AlertsService
	}

	AlertsService interface {
		SendAlert(ctx context.Context, params dto.SendAlertParams) error
	}
)

func NewInvoiceConsumer(
	alertsService AlertsService,
) *InvoiceConsumer {
	return &InvoiceConsumer{
		alertsService: alertsService,
	}
}

func (c *InvoiceConsumer) Consume(ctx context.Context, msg []byte) error {
	invoice := new(model.InvoiceMessage)
	err := json.Unmarshal(msg, &invoice)
	if err != nil {
		return fmt.Errorf("json.Unmarshal: %v", err)
	}

	if invoice.Status != invoices_service.InvoiceStatus_MANUAL_CONTROL {
		return nil
	}

	err = c.alertsService.SendAlert(ctx, dto.SendAlertParams{
		Message: alertMessage(invoice),
	})
	if err != nil {
		return fmt.Errorf("alertsService.SendAlerts: %w", err)
	}

	return nil
}

func alertMessage(invoice *model.InvoiceMessage) string {
	return fmt.Sprintf("MANUAL_CONTROL\nInvoiceID: %s \nClientID: %s \nTotal: $%.2f \nChain: %s",
		invoice.ID,
		invoice.ClientID,
		float64(invoice.UsdCentsAmount)/100,
		invoice.Chain,
	)
}
