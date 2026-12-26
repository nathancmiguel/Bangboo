package automod

import (
	"log/slog"
	"time"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/snowflake/v2"

	"github.com/nathancmiguel/Bangboo/internal/data"
)

const (
	deletedMessageWindow = 7 * 24 * time.Hour
	longTimeMemberAge    = 7 * 24 * time.Hour
	auditLogReason       = "Captured by mousetrap."
	hackedAccountDM      = "Hello! Bangboo has identified that your account sent a series of suspicious messages on the server's channels. " +
		"As you are a long-time member of the server, your ban has been automatically removed since your account was likely hacked. " +
		"I recommend that you review your account security!"
)

type Service struct {
	data   *data.Data
	logger *slog.Logger
}

func NewService(appData *data.Data, logger *slog.Logger) *Service {
	return &Service{
		data:   appData,
		logger: logger,
	}
}

// Mousetrap bans anyone who posts in the configured trap channel, deleting 7 days
// of messages. Long-time members (>7 days) are warned by DM and immediately unbanned
// (likely compromised account).
func (s *Service) Mousetrap(e *events.MessageCreate) {
	if e.Message.Author.Bot || e.GuildID == nil {
		return
	}

	guildID := *e.GuildID
	if e.Message.ChannelID != s.data.Guild.Channels.Mousetrap {
		return
	}

	client := e.Client()
	user := e.Message.Author

	// Never ban the guild owner.
	if guild, ok := client.Caches.Guild(guildID); ok && guild.OwnerID == user.ID {
		return
	}

	longTimeMember := isLongTimeMember(e.Message.Member)

	// Send DM before banning so the bot still shares a guild with the user.
	if longTimeMember {
		s.trySendDM(client, user.ID)
	}

	// Best-effort message deletion (the ban below also purges recent messages).
	if err := client.Rest.DeleteMessage(e.ChannelID, e.MessageID, rest.WithReason(auditLogReason)); err != nil {
		s.logger.Debug("mousetrap could not delete message",
			slog.Uint64("user_id", uint64(user.ID)),
			slog.Any("error", err),
		)
	}

	if err := client.Rest.AddBan(guildID, user.ID, deletedMessageWindow, rest.WithReason(auditLogReason)); err != nil {
		s.logger.Error("mousetrap could not ban user",
			slog.Uint64("user_id", uint64(user.ID)),
			slog.Uint64("guild_id", uint64(guildID)),
			slog.Any("error", err),
		)
		return
	}

	if longTimeMember {
		if err := client.Rest.DeleteBan(guildID, user.ID, rest.WithReason(auditLogReason)); err != nil {
			s.logger.Error("mousetrap could not unban long-time member",
				slog.Uint64("user_id", uint64(user.ID)),
				slog.Uint64("guild_id", uint64(guildID)),
				slog.Any("error", err),
			)
		}
	}

	s.logger.Info("mousetrap captured user",
		slog.Uint64("user_id", uint64(user.ID)),
		slog.Uint64("guild_id", uint64(guildID)),
		slog.Bool("unbanned", longTimeMember),
	)
}

func isLongTimeMember(member *discord.Member) bool {
	if member == nil || member.JoinedAt == nil {
		return false
	}
	return time.Since(*member.JoinedAt) > longTimeMemberAge
}

func (s *Service) trySendDM(client *bot.Client, userID snowflake.ID) {
	dmChannel, err := client.Rest.CreateDMChannel(userID)
	if err != nil {
		s.logger.Info("mousetrap could not open DM channel",
			slog.Uint64("user_id", uint64(userID)),
			slog.Any("error", err),
		)
		return
	}

	embed := discord.NewEmbed().
		WithColor(s.data.Colors.Warning).
		WithDescription(hackedAccountDM)

	if _, err := client.Rest.CreateMessage(dmChannel.ID(), discord.MessageCreate{
		Embeds: []discord.Embed{embed},
	}); err != nil {
		s.logger.Info("mousetrap could not send DM",
			slog.Uint64("user_id", uint64(userID)),
			slog.Any("error", err),
		)
	}
}
