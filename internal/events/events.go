package events

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"

	"github.com/nathancmiguel/Bangboo/internal/data"
	"github.com/nathancmiguel/Bangboo/internal/middleware"
	"github.com/nathancmiguel/Bangboo/internal/services/automod"
	"github.com/nathancmiguel/Bangboo/internal/services/global"
)

func NewListener(
	appData *data.Data,
	globalSvc *global.Service,
	automodSvc *automod.Service,
	logger *slog.Logger,
) bot.EventListener {
	sendCardToChannel := func(client *bot.Client, channelID snowflake.ID, user discord.User, eventType global.MemberEvent) error {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		png, err := globalSvc.GenerateCard(ctx, user, eventType)
		if err != nil {
			return fmt.Errorf("generate card: %w", err)
		}

		_, err = client.Rest.CreateMessage(channelID, discord.MessageCreate{
			Content: fmt.Sprintf("<t:%d:F>", time.Now().Unix()),
			Files:   []*discord.File{discord.NewFile("card.png", "", bytes.NewReader(png))},
		})
		return err
	}

	sendCardToSystemChannel := func(client *bot.Client, guildID snowflake.ID, user discord.User, eventType global.MemberEvent) error {
		channelID, ok := resolveSystemChannelID(client, guildID, logger)
		if !ok {
			logger.Warn("guild has no system channel configured; skipping member card",
				slog.Uint64("guild_id", uint64(guildID)),
			)
			return nil
		}
		return sendCardToChannel(client, channelID, user, eventType)
	}

	return &events.ListenerAdapter{
		OnReady: middleware.EventHandler(logger, "ready", func(e *events.Ready) error {
			logger.Info(fmt.Sprintf("● %s online ✓", e.User.Username))
			return nil
		}),

		OnMessageCreate: middleware.EventHandler(logger, "message_create", func(e *events.MessageCreate) error {
			automodSvc.Mousetrap(e)
			return nil
		}),

		OnGuildMemberJoin: middleware.EventHandler(logger, "guild_member_join", func(e *events.GuildMemberJoin) error {
			if e.Member.User.Bot {
				return nil
			}
			return sendCardToSystemChannel(e.Client(), e.GuildID, e.Member.User, global.EventJoin)
		}),

		OnGuildMemberLeave: middleware.EventHandler(logger, "guild_member_leave", func(e *events.GuildMemberLeave) error {
			if e.User.Bot {
				return nil
			}

			// Skip the leave card if the member was banned (GuildBan sends the mod card instead).
			ban, err := e.Client().Rest.GetBan(e.GuildID, e.User.ID)
			if err != nil {
				var restErr *rest.Error
				if !errors.As(err, &restErr) || restErr.Response.StatusCode != http.StatusNotFound {
					logger.Warn("failed to check ban status on member leave", slog.Any("error", err))
				}
			} else if ban != nil {
				return nil
			}

			return sendCardToSystemChannel(e.Client(), e.GuildID, e.User, global.EventLeave)
		}),

		OnGuildMemberUpdate: middleware.EventHandler(logger, "guild_member_update", func(e *events.GuildMemberUpdate) error {
			if e.Member.User.Bot {
				return nil
			}

			boosterRole := appData.Guild.Roles.Boosters
			hasRole := slices.Contains(e.Member.RoleIDs, boosterRole)
			isBoosting := e.Member.PremiumSince != nil

			if !isBoosting && hasRole {
				return e.Client().Rest.RemoveMemberRole(e.GuildID, e.Member.User.ID, boosterRole)
			}
			if !isBoosting || hasRole {
				return nil
			}

			if err := e.Client().Rest.AddMemberRole(e.GuildID, e.Member.User.ID, boosterRole); err != nil {
				return fmt.Errorf("add booster role: %w", err)
			}
			return sendCardToChannel(e.Client(), appData.Guild.Channels.Announcement, e.Member.User, global.EventBoost)
		}),

		OnGuildBan: middleware.EventHandler(logger, "guild_ban", func(e *events.GuildBan) error {
			if e.User.Bot {
				return nil
			}
			return sendCardToSystemChannel(e.Client(), e.GuildID, e.User, global.EventMod)
		}),
	}
}

func resolveSystemChannelID(client *bot.Client, guildID snowflake.ID, logger *slog.Logger) (snowflake.ID, bool) {
	if guild, ok := client.Caches.Guild(guildID); ok {
		if guild.SystemChannelID != nil {
			return *guild.SystemChannelID, true
		}
		return 0, false
	}

	guild, err := client.Rest.GetGuild(guildID, false)
	if err != nil {
		logger.Error("failed to fetch guild for system channel",
			slog.Uint64("guild_id", uint64(guildID)),
			slog.Any("error", err),
		)
		return 0, false
	}
	if guild.SystemChannelID == nil {
		return 0, false
	}
	return *guild.SystemChannelID, true
}
