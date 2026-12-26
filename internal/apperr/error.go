package apperr

import (
	"errors"
	"fmt"
	"strings"

	"github.com/disgoorg/disgo/discord"

	"github.com/nathancmiguel/Bangboo/internal/data"
)

// BotError represents an error whose message is safe to show directly to the user.
type BotError struct {
	Message  string
	Deferred bool
	Err      error
}

func (e *BotError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *BotError) Unwrap() error {
	return e.Err
}

// New creates a user-facing BotError.
func New(message string) *BotError {
	return &BotError{Message: message}
}

// Wrap creates a user-facing BotError wrapping an underlying cause.
func Wrap(message string, err error) *BotError {
	return &BotError{Message: message, Err: err}
}

// NewDeferred creates a user-facing BotError for an already-deferred interaction.
func NewDeferred(message string, err error) *BotError {
	return &BotError{Message: message, Deferred: true, Err: err}
}

// Summary extracts a short, user-facing error message.
func Summary(err error) string {
	if err == nil {
		return "An unexpected error occurred."
	}

	var botErr *BotError
	if errors.As(err, &botErr) && strings.TrimSpace(botErr.Message) != "" {
		return botErr.Message
	}

	msg := strings.TrimSpace(err.Error())
	if msg == "" {
		return "An unexpected error occurred."
	}
	if len(msg) > 200 {
		return msg[:200] + "..."
	}
	return msg
}

// ErrorEmbed builds a red error embed prefixed with the 'X' emoji from emojis.json.
func ErrorEmbed(appData *data.Data, err error) discord.Embed {
	emojiPrefix := "❌"
	if e, ok := appData.Emojis.Get("action_x"); ok {
		emojiPrefix = e.String()
	}

	return discord.NewEmbed().
		WithColor(appData.Colors.Danger).
		WithDescription(fmt.Sprintf("%s %s", emojiPrefix, Summary(err)))
}

// ErrorComponents builds a Components V2 red container prefixed with the 'X' emoji.
// Used when updating an interaction message that already has MessageFlagIsComponentsV2 set.
func ErrorComponents(appData *data.Data, err error) []discord.LayoutComponent {
	emojiPrefix := "❌"
	if e, ok := appData.Emojis.Get("action_x"); ok {
		emojiPrefix = e.String()
	}

	return []discord.LayoutComponent{
		discord.NewContainer(
			discord.NewTextDisplay(fmt.Sprintf("%s %s", emojiPrefix, Summary(err))),
		).WithAccentColor(appData.Colors.Danger),
	}
}
