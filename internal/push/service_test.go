package push

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

type repositoryStub struct {
	tokens    []string
	tokensErr error
	forgotten []string
}

func (r *repositoryStub) Save(context.Context, string, string, string) error { return nil }
func (r *repositoryStub) Remove(context.Context, string, string) error       { return nil }
func (r *repositoryStub) Forget(_ context.Context, token string) error {
	r.forgotten = append(r.forgotten, token)
	return nil
}
func (r *repositoryStub) Tokens(context.Context, string, int) ([]string, error) {
	return r.tokens, r.tokensErr
}

type senderStub struct {
	sent []string
	errs map[string]error
}

func (s *senderStub) Send(ctx context.Context, token string, _ Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.sent = append(s.sent, token)
	return s.errs[token]
}

func newTestService(repo Repository, sender Sender) *Service {
	s := NewService(repo, sender)
	s.run = func(send func()) { send() }
	return s
}

func TestPreparedMessageOutlivesTheRequestAndTheTokens(t *testing.T) {
	repo := &repositoryStub{tokens: []string{"a", "b"}}
	sender := &senderStub{}
	ctx, cancel := context.WithCancel(context.Background())
	notify := newTestService(repo, sender).Prepare(ctx, "user_1")
	repo.tokens = nil
	cancel()
	notify(Message{Title: "t", Body: "b"})
	if !slices.Equal(sender.sent, []string{"a", "b"}) {
		t.Fatalf("sent = %v", sender.sent)
	}
}

func TestSendForgetsGoneTokensAndCarriesOn(t *testing.T) {
	repo := &repositoryStub{tokens: []string{"gone", "broken", "good"}}
	sender := &senderStub{errs: map[string]error{"gone": ErrTokenGone, "broken": errors.New("firebase down")}}
	newTestService(repo, sender).Prepare(context.Background(), "user_1")(Message{})
	if !slices.Equal(sender.sent, []string{"gone", "broken", "good"}) {
		t.Fatalf("sent = %v", sender.sent)
	}
	if !slices.Equal(repo.forgotten, []string{"gone"}) {
		t.Fatalf("forgotten = %v", repo.forgotten)
	}
}

func TestPrepareNeverFailsTheCaller(t *testing.T) {
	newTestService(&repositoryStub{tokensErr: errors.New("database down")}, &senderStub{}).
		Prepare(context.Background(), "user_1")(Message{})
	newTestService(&repositoryStub{tokens: []string{"a"}}, nil).
		Prepare(context.Background(), "user_1")(Message{})
}

func TestFCMSend(t *testing.T) {
	tests := map[string]struct {
		status   int
		body     string
		wantErr  bool
		wantGone bool
	}{
		"delivered":   {http.StatusOK, `{"name":"projects/p/messages/1"}`, false, false},
		"uninstalled": {http.StatusNotFound, `{"error":{"status":"NOT_FOUND","details":[{"errorCode":"UNREGISTERED"}]}}`, true, true},
		"no project":  {http.StatusNotFound, `{"error":{"status":"NOT_FOUND"}}`, true, false},
		"outage":      {http.StatusServiceUnavailable, `oops`, true, false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var got fcmRequest
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/projects/my-project/messages:send" {
					t.Errorf("path = %q", r.URL.Path)
				}
				if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
					t.Error(err)
				}
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(test.body))
			}))
			defer server.Close()

			err := newFCM(server.Client(), server.URL, "my-project").
				Send(context.Background(), "token", Message{Title: "Title", Body: "Body"})
			if (err != nil) != test.wantErr || errors.Is(err, ErrTokenGone) != test.wantGone {
				t.Fatalf("err = %v", err)
			}
			want := fcmMessage{FID: "token", Notification: fcmNotification{Title: "Title", Body: "Body"}}
			if got.Message != want {
				t.Fatalf("message = %+v", got.Message)
			}
		})
	}
}

func TestNewFCMRejectsBadCredentials(t *testing.T) {
	for _, value := range []string{"nope", "{}", `{"project_id":"p"}`} {
		if _, err := NewFCM(value); err == nil {
			t.Errorf("NewFCM(%q) succeeded", value)
		}
	}
}

func TestTestReportsWhatFirebaseAccepted(t *testing.T) {
	tokens := []string{"gone", "broken", "good"}
	errs := map[string]error{"gone": ErrTokenGone, "broken": errors.New("firebase down")}
	tests := map[string]struct {
		repo   *repositoryStub
		sender Sender
		want   Delivery
	}{
		"push is off":  {&repositoryStub{tokens: tokens}, nil, Delivery{}},
		"no installs":  {&repositoryStub{}, &senderStub{}, Delivery{Enabled: true}},
		"some refused": {&repositoryStub{tokens: tokens}, &senderStub{errs: errs}, Delivery{Enabled: true, Installs: 3, Accepted: 1}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := newTestService(test.repo, test.sender).Test(context.Background(), "user_1", Message{})
			if err != nil || *got != test.want {
				t.Fatalf("got %+v, err = %v", got, err)
			}
		})
	}

	repo := &repositoryStub{tokensErr: errors.New("database down")}
	if _, err := newTestService(repo, &senderStub{}).Test(context.Background(), "user_1", Message{}); err == nil {
		t.Fatal("a failed token lookup was hidden")
	}
}
