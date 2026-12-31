package push

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// ErrTokenGone is returned by a Sender when the app install no longer exists.
var ErrTokenGone = errors.New("push token is no longer registered")

const (
	// maxTokensPerUser bounds how many installs one notification reaches.
	maxTokensPerUser = 20
	// sendTimeout bounds one notification to all of a user's installs.
	sendTimeout = 15 * time.Second
)

// Sender delivers a message to one app install.
type Sender interface {
	Send(ctx context.Context, token string, message Message) error
}

// Service stores push tokens and sends notifications.
type Service struct {
	repo   Repository
	sender Sender
	// run starts a send in the background; tests run it in place.
	run func(func())
}

// NewService creates a new push service. A nil sender keeps storing tokens
// but sends nothing, for servers without Firebase credentials.
func NewService(repo Repository, sender Sender) *Service {
	return &Service{repo: repo, sender: sender, run: func(send func()) { go send() }}
}

// Save registers an app install for the user.
func (s *Service) Save(ctx context.Context, userID string, req SaveTokenRequest) error {
	if err := s.repo.Save(ctx, userID, req.Token, req.Platform); err != nil {
		return fmt.Errorf("save push token: %w", err)
	}
	return nil
}

// Remove stops notifications to one of the user's app installs.
func (s *Service) Remove(ctx context.Context, userID, token string) error {
	if err := s.repo.Remove(ctx, userID, token); err != nil {
		return fmt.Errorf("remove push token: %w", err)
	}
	return nil
}

// Prepare looks up where to reach the user now and returns a function that
// sends them a message. Splitting the two lets a caller delete the user, and
// their tokens, in between. Sending happens in the background and never
// fails the caller: problems are only logged.
func (s *Service) Prepare(ctx context.Context, userID string) func(Message) {
	if s.sender == nil {
		return func(Message) {}
	}
	tokens, err := s.repo.Tokens(ctx, userID, maxTokensPerUser)
	if err != nil {
		slog.ErrorContext(ctx, "push tokens lookup failed", "user_id", userID, "error", err)
		return func(Message) {}
	}
	return func(message Message) {
		if len(tokens) == 0 {
			return
		}
		s.run(func() {
			// The request may end before the send does.
			sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), sendTimeout)
			defer cancel()
			s.send(sendCtx, userID, tokens, message)
		})
	}
}

// Test sends the user a message now and reports how it went, so an admin can
// check that notifications work.
func (s *Service) Test(ctx context.Context, userID string, message Message) (*Delivery, error) {
	if s.sender == nil {
		return &Delivery{}, nil
	}
	tokens, err := s.repo.Tokens(ctx, userID, maxTokensPerUser)
	if err != nil {
		return nil, fmt.Errorf("list push tokens: %w", err)
	}
	sendCtx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	accepted := s.send(sendCtx, userID, tokens, message)
	return &Delivery{Enabled: true, Installs: len(tokens), Accepted: accepted}, nil
}

// send returns how many installs Firebase accepted the message for.
func (s *Service) send(ctx context.Context, userID string, tokens []string, message Message) int {
	accepted := 0
	for _, token := range tokens {
		err := s.sender.Send(ctx, token, message)
		if err == nil {
			accepted++
		}
		if errors.Is(err, ErrTokenGone) {
			err = s.repo.Forget(ctx, token)
		}
		if err != nil {
			slog.ErrorContext(ctx, "push notification failed", "user_id", userID, "error", err)
		}
	}
	return accepted
}
