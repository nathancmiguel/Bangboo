package middleware

import (
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"strings"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"
	"github.com/disgoorg/disgo/rest"

	"github.com/nathancmiguel/Bangboo/internal/apperr"
	"github.com/nathancmiguel/Bangboo/internal/data"
)

// Discord error code: "Interaction has already been acknowledged".
const alreadyAcknowledgedCode = 40060

// InteractionError intercepts returned errors and panics from interaction handlers
// (slash commands, buttons, modals), logs the full error, and replies with an ephemeral
// red embed containing the 'X' emoji and a short summary.
func InteractionError(appData *data.Data, logger *slog.Logger) handler.Middleware {
	return func(next handler.Handler) handler.Handler {
		return func(e *handler.InteractionEvent) (retErr error) {
			defer func() {
				if r := recover(); r != nil {
					panicErr := fmt.Errorf("panic recovered: %v", r)
					logger.Error("interaction panicked",
						slog.String("interaction", interactionName(e)),
						slog.Any("panic", r),
						slog.String("stack", string(debug.Stack())),
					)
					respondWithError(e, appData, logger, panicErr)
					retErr = nil
				}
			}()

			err := next(e)
			if err == nil {
				return nil
			}

			logger.Error("interaction failed",
				slog.String("interaction", interactionName(e)),
				slog.Any("error", err),
			)

			respondWithError(e, appData, logger, err)
			return nil
		}
	}
}

func respondWithError(e *handler.InteractionEvent, appData *data.Data, logger *slog.Logger, err error) {
	embed := apperr.ErrorEmbed(appData, err)

	var botErr *apperr.BotError
	deferred := errors.As(err, &botErr) && botErr.Deferred

	if !deferred {
		createErr := e.CreateMessage(discord.MessageCreate{
			Embeds: []discord.Embed{embed},
			Flags:  discord.MessageFlagEphemeral,
		})
		if createErr == nil {
			return
		}
		if !isAlreadyAcknowledged(createErr) {
			logger.Error("failed to send error response",
				slog.String("interaction", interactionName(e)),
				slog.Any("error", createErr),
			)
			return
		}
	}

	if _, updateErr := e.UpdateInteractionResponse(discord.MessageUpdate{
		Embeds: &[]discord.Embed{embed},
	}); updateErr != nil {
		if isComponentsV2Error(updateErr) {
			components := apperr.ErrorComponents(appData, err)
			if _, v2Err := e.UpdateInteractionResponse(discord.MessageUpdate{
				Components: &components,
			}); v2Err == nil {
				return
			} else {
				updateErr = v2Err
			}
		}
		logger.Error("failed to update interaction with error response",
			slog.String("interaction", interactionName(e)),
			slog.Any("error", updateErr),
		)
	}
}

func isAlreadyAcknowledged(err error) bool {
	var restErr *rest.Error
	return errors.As(err, &restErr) && restErr.Code == alreadyAcknowledgedCode
}

func isComponentsV2Error(err error) bool {
	return err != nil && strings.Contains(err.Error(), "MESSAGE_CANNOT_USE_LEGACY_FIELDS_WITH_COMPONENTS_V2")
}

func interactionName(e *handler.InteractionEvent) string {
	switch i := e.Interaction.(type) {
	case discord.ApplicationCommandInteraction:
		return "/" + i.Data.CommandName()
	case discord.ComponentInteraction:
		return "component:" + i.Data.CustomID()
	case discord.ModalSubmitInteraction:
		return "modal:" + i.Data.CustomID
	default:
		return fmt.Sprintf("type:%d", e.Type())
	}
}

// EventHandler wraps a gateway event listener to recover from panics and log errors.
func EventHandler[E any](logger *slog.Logger, name string, fn func(e E) error) func(e E) {
	return func(e E) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("gateway event panicked",
					slog.String("event", name),
					slog.Any("panic", r),
					slog.String("stack", string(debug.Stack())),
				)
			}
		}()

		if err := fn(e); err != nil {
			logger.Error("gateway event failed",
				slog.String("event", name),
				slog.Any("error", err),
			)
		}
	}
}
