package admin

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/clerk/clerk-sdk-go/v2/invitation"
	"github.com/clerk/clerk-sdk-go/v2/user"
)

// Identity is a user as the identity provider knows them.
type Identity struct {
	ID string
	// Email is the primary address, in lowercase.
	Email string
	// EmailVerified is whether the user proved they own Email.
	EmailVerified bool
	FirstName     string
	LastName      string
	ImageURL      string
	Suspended     bool
	CreatedAt     time.Time
	LastActiveAt  *time.Time
}

// Users reads and changes sign-in identities. Methods that target one user
// return ErrUserNotFound when it doesn't exist.
type Users interface {
	Get(ctx context.Context, userID string) (*Identity, error)
	// List returns one page of matching users, newest first, and how many
	// match in all. A nil suspended matches everyone.
	List(ctx context.Context, query string, suspended *bool, limit, offset int) ([]Identity, int64, error)
	// ListByID returns the given users; ids nobody has are left out. It takes
	// at most 100 ids.
	ListByID(ctx context.Context, userIDs []string) ([]Identity, error)
	UpdateName(ctx context.Context, userID string, first, last *string) (*Identity, error)
	// Suspend ends the user's sessions and blocks new ones.
	Suspend(ctx context.Context, userID string) (*Identity, error)
	Unsuspend(ctx context.Context, userID string) (*Identity, error)
	// Exists reports whether an account uses the email.
	Exists(ctx context.Context, email string) (bool, error)
	// Invite emails a sign-up link and returns the invitation's id.
	Invite(ctx context.Context, email string) (string, error)
	// RevokeInvitation cancels a sign-up link. One that was used or is gone
	// counts as done.
	RevokeInvitation(ctx context.Context, invitationID string) error
}

// ClerkUsers is Users through the Clerk Backend API, using the secret key set
// with clerk.SetKey.
type ClerkUsers struct{}

func (ClerkUsers) Get(ctx context.Context, userID string) (*Identity, error) {
	return identity(user.Get(ctx, userID))
}

func (ClerkUsers) List(ctx context.Context, query string, suspended *bool, limit, offset int) ([]Identity, int64, error) {
	params := &user.ListParams{OrderBy: clerk.String("-created_at"), Banned: suspended}
	params.Limit = clerk.Int64(int64(limit))
	params.Offset = clerk.Int64(int64(offset))
	if query != "" {
		params.Query = &query
	}
	page, err := user.List(ctx, params)
	if err != nil {
		return nil, 0, err
	}
	out := make([]Identity, 0, len(page.Users))
	for _, u := range page.Users {
		out = append(out, toIdentity(u))
	}
	return out, page.TotalCount, nil
}

func (ClerkUsers) ListByID(ctx context.Context, userIDs []string) ([]Identity, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	params := &user.ListParams{UserIDs: userIDs}
	// Clerk's default page is smaller than ours.
	params.Limit = clerk.Int64(int64(len(userIDs)))
	users, err := user.ListWithoutCount(ctx, params)
	if err != nil {
		return nil, err
	}
	out := make([]Identity, 0, len(users))
	for _, u := range users {
		out = append(out, toIdentity(u))
	}
	return out, nil
}

func (ClerkUsers) UpdateName(ctx context.Context, userID string, first, last *string) (*Identity, error) {
	return identity(user.Update(ctx, userID, &user.UpdateParams{FirstName: first, LastName: last}))
}

func (ClerkUsers) Suspend(ctx context.Context, userID string) (*Identity, error) {
	return identity(user.Ban(ctx, userID))
}

func (ClerkUsers) Unsuspend(ctx context.Context, userID string) (*Identity, error) {
	return identity(user.Unban(ctx, userID))
}

func (ClerkUsers) Exists(ctx context.Context, email string) (bool, error) {
	users, err := user.ListWithoutCount(ctx, &user.ListParams{EmailAddresses: []string{email}})
	return len(users) > 0, err
}

func (ClerkUsers) Invite(ctx context.Context, email string) (string, error) {
	created, err := invitation.Create(ctx, &invitation.CreateParams{
		EmailAddress: email,
		// A leftover invitation for the same email must not block this one.
		IgnoreExisting: clerk.Bool(true),
	})
	if err != nil {
		return "", err
	}
	return created.ID, nil
}

func (ClerkUsers) RevokeInvitation(ctx context.Context, invitationID string) error {
	_, err := invitation.Revoke(ctx, invitationID)
	switch clerkStatus(err) {
	case http.StatusNotFound, http.StatusBadRequest, http.StatusUnprocessableEntity:
		return nil
	}
	return err
}

func identity(u *clerk.User, err error) (*Identity, error) {
	if clerkStatus(err) == http.StatusNotFound {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	out := toIdentity(u)
	return &out, nil
}

// clerkStatus is the HTTP status of a Clerk API error, or 0.
func clerkStatus(err error) int {
	var apiErr *clerk.APIErrorResponse
	if errors.As(err, &apiErr) {
		return apiErr.HTTPStatusCode
	}
	return 0
}

func toIdentity(u *clerk.User) Identity {
	out := Identity{
		ID:        u.ID,
		FirstName: deref(u.FirstName),
		LastName:  deref(u.LastName),
		ImageURL:  deref(u.ImageURL),
		Suspended: u.Banned,
		CreatedAt: time.UnixMilli(u.CreatedAt).UTC(),
	}
	if u.LastActiveAt != nil {
		at := time.UnixMilli(*u.LastActiveAt).UTC()
		out.LastActiveAt = &at
	}
	for _, address := range u.EmailAddresses {
		if u.PrimaryEmailAddressID != nil && address.ID == *u.PrimaryEmailAddressID {
			out.Email = strings.ToLower(address.EmailAddress)
			out.EmailVerified = address.Verification != nil && address.Verification.Status == "verified"
		}
	}
	return out
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
