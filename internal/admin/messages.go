package admin

import "go-aiq-backend/internal/push"

// What a user is told after an admin changes something. These show on the
// lock screen, so they never name the user, a monitor or a place.
var (
	messageNameChanged = push.Message{
		Title: "Your account was updated",
		Body:  "An Open AIQ admin changed the name on your account.",
	}
	messageSuspended = push.Message{
		Title: "Your account is suspended",
		Body:  "An Open AIQ admin suspended your account. Your monitors keep recording.",
	}
	messageRestored = push.Message{
		Title: "Your account is back",
		Body:  "An Open AIQ admin restored your account. You can sign in again.",
	}
	messageDeleted = push.Message{
		Title: "Your account was deleted",
		Body:  "An Open AIQ admin deleted your account, its monitors and their data.",
	}
	messageTest = push.Message{
		Title: "Test notification",
		Body:  "An Open AIQ admin sent this to check notifications work. Nothing changed.",
	}
	messageMonitorChanged = push.Message{
		Title: "Monitor settings changed",
		Body:  "An Open AIQ admin changed the settings of one of your monitors.",
	}
	messageMonitorDeleted = push.Message{
		Title: "Monitor deleted",
		Body:  "An Open AIQ admin deleted one of your monitors and its data.",
	}
)
