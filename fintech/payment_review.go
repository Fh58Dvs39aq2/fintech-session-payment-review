package fintech

import "time"

type PaymentEvent struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Amount    int64     `json:"amount_cents"`
	Currency  string    `json:"currency"`
	Decision  string    `json:"decision"`
	CreatedAt time.Time `json:"created_at"`
}

type Notification struct {
	PaymentID string    `json:"payment_id"`
	Kind      string    `json:"kind"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Service) RecordPayment(userID, paymentID string, amount int64, currency string) PaymentEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.payments[paymentID]; ok {
		return existing
	}

	decision := "accepted"
	if amount >= 100_000 {
		decision = "manual_review"
	}
	event := PaymentEvent{
		ID: paymentID, UserID: userID, Amount: amount, Currency: currency,
		Decision: decision, CreatedAt: s.now().UTC(),
	}

	s.payments[paymentID] = event
	s.notifications = append(s.notifications, Notification{
		PaymentID: paymentID, Kind: "payment_decision",
		Message:   "payment " + paymentID + " recorded as " + decision,
		CreatedAt: event.CreatedAt,
	})
	return event
}

func (s *Service) Notifications() []Notification {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Notification(nil), s.notifications...)
}
