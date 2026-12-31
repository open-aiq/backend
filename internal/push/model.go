package push

// SaveTokenRequest registers an app install for push notifications.
type SaveTokenRequest struct {
	Token    string `json:"token" mod:"trim" validate:"required,max=4096" example:"cQ7xK2mPT0uE9vB4nLr8Ys"`
	Platform string `json:"platform" validate:"required,oneof=ios android" example:"ios"`
}

// RemoveTokenRequest names the token to stop sending to.
type RemoveTokenRequest struct {
	Token string `json:"token" mod:"trim" validate:"required,max=4096" example:"cQ7xK2mPT0uE9vB4nLr8Ys"`
}

// Message is a notification. It shows on the lock screen, so it must not
// carry names, readings or places.
type Message struct {
	Title string
	Body  string
}
