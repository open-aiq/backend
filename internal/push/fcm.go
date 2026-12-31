package push

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/jwt"
)

const (
	fcmBaseURL  = "https://fcm.googleapis.com"
	fcmScope    = "https://www.googleapis.com/auth/firebase.messaging"
	fcmTokenURL = "https://oauth2.googleapis.com/token"
)

// FCM sends notifications through Firebase Cloud Messaging's HTTP v1 API,
// which reaches Android directly and iPhones through Apple's push service.
type FCM struct {
	client   *http.Client
	endpoint string
}

// NewFCM creates a sender from a Firebase service account key (the JSON file
// the Firebase console downloads).
func NewFCM(serviceAccountJSON string) (*FCM, error) {
	var account struct {
		ProjectID    string `json:"project_id"`
		ClientEmail  string `json:"client_email"`
		PrivateKeyID string `json:"private_key_id"`
		PrivateKey   string `json:"private_key"`
	}
	// The decoder's error can quote the input, so it isn't wrapped.
	if err := json.Unmarshal([]byte(serviceAccountJSON), &account); err != nil {
		return nil, errors.New("firebase service account is not valid JSON")
	}
	if account.ProjectID == "" || account.ClientEmail == "" || account.PrivateKey == "" {
		return nil, errors.New("firebase service account needs project_id, client_email and private_key")
	}
	credentials := &jwt.Config{
		Email:        account.ClientEmail,
		PrivateKey:   []byte(account.PrivateKey),
		PrivateKeyID: account.PrivateKeyID,
		Scopes:       []string{fcmScope},
		TokenURL:     fcmTokenURL,
	}
	background := context.Background()
	client := oauth2.NewClient(background, credentials.TokenSource(background))
	client.Timeout = sendTimeout
	return newFCM(client, fcmBaseURL, account.ProjectID), nil
}

func newFCM(client *http.Client, baseURL, projectID string) *FCM {
	return &FCM{
		client:   client,
		endpoint: baseURL + "/v1/projects/" + url.PathEscape(projectID) + "/messages:send",
	}
}

type fcmNotification struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type fcmMessage struct {
	// FID is a Firebase Installation ID, which replaced registration tokens.
	FID          string          `json:"fid"`
	Notification fcmNotification `json:"notification"`
}

type fcmRequest struct {
	Message fcmMessage `json:"message"`
}

// Send delivers one message. It returns ErrTokenGone when Firebase says the
// app was uninstalled or its registration expired.
func (f *FCM) Send(ctx context.Context, token string, message Message) error {
	body, err := json.Marshal(fcmRequest{Message: fcmMessage{
		FID:          token,
		Notification: fcmNotification(message),
	}})
	if err != nil {
		return fmt.Errorf("encode push message: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build push request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := f.client.Do(req)
	if err != nil {
		return fmt.Errorf("send push message: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusOK {
		return nil
	}

	var failure struct {
		Error struct {
			Status  string `json:"status"`
			Details []struct {
				ErrorCode string `json:"errorCode"`
			} `json:"details"`
		} `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&failure)
	for _, detail := range failure.Error.Details {
		if detail.ErrorCode == "UNREGISTERED" {
			return ErrTokenGone
		}
	}
	return fmt.Errorf("send push message: firebase answered %d %s", res.StatusCode, failure.Error.Status)
}
