package fintech

import (
	"context"
	"testing"
	"time"
)

type acceptingVerifier struct{}

func (acceptingVerifier) VerifyCaptcha(context.Context, string, string) error { return nil }

func TestPaymentDecisionAndAuditNotification(t *testing.T) {
	fixed := time.Date(2026, 8, 12, 9, 30, 0, 0, time.UTC)
	tests := []struct {
		name     string
		amount   int64
		decision string
	}{
		{name: "routine payment", amount: 25_00, decision: "accepted"},
		{name: "high value payment", amount: 100_000, decision: "manual_review"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewService(acceptingVerifier{}, func() time.Time { return fixed })
			event := service.RecordPayment("user-7", "pay-42", tt.amount, "USD")
			if event.Decision != tt.decision {
				t.Fatalf("decision = %q, want %q", event.Decision, tt.decision)
			}
			notices := service.Notifications()
			if len(notices) != 1 || notices[0].PaymentID != event.ID || notices[0].CreatedAt != fixed {
				t.Fatalf("audit notification = %#v", notices)
			}
			repeated := service.RecordPayment("user-7", "pay-42", tt.amount+1, "USD")
			if repeated != event || len(service.Notifications()) != 1 {
				t.Fatal("repeated payment ID changed the event or duplicated its notification")
			}
		})
	}
}
