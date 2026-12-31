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

// Delivery is how a message sent with Service.Test fared.
type Delivery struct {
	// Enabled is false when the server has no Firebase credentials.
	Enabled bool `json:"enabled"`
	// Installs is how many app installs the user has registered.
	Installs int `json:"installs" example:"2"`
	// Accepted is how many of them Firebase took the message for. The phone
	// may still not show it, e.g. while it's offline.
	Accepted int `json:"accepted" example:"1"`
}
