package push

import (
	"context"

	entsql "entgo.io/ent/dialect/sql"

	"go-aiq-backend/internal/platform/ent"
	entpushtoken "go-aiq-backend/internal/platform/ent/pushtoken"
)

// Repository defines the data access interface for push tokens.
type Repository interface {
	// Save stores the token for the user, taking it over from any other user.
	Save(ctx context.Context, userID, token, platform string) error
	// Remove deletes the token when the user holds it.
	Remove(ctx context.Context, userID, token string) error
	// Forget deletes the token whoever holds it.
	Forget(ctx context.Context, token string) error
	// Tokens returns the user's most recently confirmed tokens.
	Tokens(ctx context.Context, userID string, limit int) ([]string, error)
}

// entRepository is an Ent-backed implementation of Repository.
type entRepository struct {
	client *ent.Client
}

// NewEntRepository creates a push token repository backed by the Ent client.
func NewEntRepository(client *ent.Client) Repository {
	return &entRepository{client: client}
}

func (r *entRepository) Save(ctx context.Context, userID, token, platform string) error {
	updated, err := r.update(ctx, userID, token, platform)
	if err != nil || updated {
		return err
	}
	err = r.client.PushToken.Create().
		SetToken(token).
		SetUserID(userID).
		SetPlatform(entpushtoken.Platform(platform)).
		Exec(ctx)
	if ent.IsConstraintError(err) {
		// Another request saved the same token in between.
		_, err = r.update(ctx, userID, token, platform)
	}
	return err
}

func (r *entRepository) update(ctx context.Context, userID, token, platform string) (bool, error) {
	n, err := r.client.PushToken.Update().
		Where(entpushtoken.Token(token)).
		SetUserID(userID).
		SetPlatform(entpushtoken.Platform(platform)).
		Save(ctx)
	return n > 0, err
}

func (r *entRepository) Remove(ctx context.Context, userID, token string) error {
	_, err := r.client.PushToken.Delete().
		Where(entpushtoken.Token(token), entpushtoken.UserID(userID)).
		Exec(ctx)
	return err
}

func (r *entRepository) Forget(ctx context.Context, token string) error {
	_, err := r.client.PushToken.Delete().Where(entpushtoken.Token(token)).Exec(ctx)
	return err
}

func (r *entRepository) Tokens(ctx context.Context, userID string, limit int) ([]string, error) {
	rows, err := r.client.PushToken.Query().
		Where(entpushtoken.UserID(userID)).
		Order(entpushtoken.ByUpdatedAt(entsql.OrderDesc())).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	tokens := make([]string, 0, len(rows))
	for _, row := range rows {
		tokens = append(tokens, row.Token)
	}
	return tokens, nil
}
