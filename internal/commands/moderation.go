package commands

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"

	"github.com/nathancmiguel/Bangboo/internal/apperr"
	"github.com/nathancmiguel/Bangboo/internal/data"
	"github.com/nathancmiguel/Bangboo/internal/services/moderation"
	"github.com/nathancmiguel/Bangboo/internal/ui"
)

const (
	maxDeleteLimit    = 100
	maxTimeoutSeconds = 28 * 24 * 60 * 60
	bulkDeleteMaxAge  = 14 * 24 * time.Hour
	banDeleteAge      = 7 * 24 * time.Hour
)

var ModerateDefinition = discord.SlashCommandCreate{
	Name:        "moderate",
	Description: "Equality before the law is the cornerstone of justice ⚖.",
	DescriptionLocalizations: map[discord.Locale]string{
		discord.LocalePortugueseBR: "A igualdade perante a lei é a base da justiça ⚖.",
	},
	Contexts: []discord.InteractionContextType{
		discord.InteractionContextTypeGuild,
	},
	Options: []discord.ApplicationCommandOption{
		discord.ApplicationCommandOptionString{
			Name:        "action",
			Description: "Moderation action to apply",
			DescriptionLocalizations: map[discord.Locale]string{
				discord.LocalePortugueseBR: "Ação de moderação a aplicar",
			},
			Required: true,
			Choices: []discord.ApplicationCommandOptionChoiceString{
				{
					Name:  "delete message",
					Value: "delete_message",
					NameLocalizations: map[discord.Locale]string{
						discord.LocalePortugueseBR: "apagar mensagem",
					},
				},
				{
					Name:  "timeout",
					Value: "timeout",
					NameLocalizations: map[discord.Locale]string{
						discord.LocalePortugueseBR: "silenciar",
					},
				},
				{
					Name:  "kick",
					Value: "kick",
					NameLocalizations: map[discord.Locale]string{
						discord.LocalePortugueseBR: "expulsar",
					},
				},
				{
					Name:  "ban",
					Value: "ban",
					NameLocalizations: map[discord.Locale]string{
						discord.LocalePortugueseBR: "banir",
					},
				},
				{
					Name:  "unban",
					Value: "unban",
					NameLocalizations: map[discord.Locale]string{
						discord.LocalePortugueseBR: "desbanir",
					},
				},
			},
		},
	},
}

type Moderation struct {
	data *data.Data
}

func NewModeration(appData *data.Data) *Moderation {
	return &Moderation{data: appData}
}

func (m *Moderation) ensureAuthorized(client *bot.Client, guildID *snowflake.ID, member *discord.ResolvedMember) (snowflake.ID, snowflake.ID, error) {
	if guildID == nil {
		return 0, 0, apperr.New("This command can only be used in a server.")
	}

	guild, ok := client.Caches.Guild(*guildID)
	if !ok {
		return 0, 0, apperr.New("Could not retrieve guild information.")
	}

	if err := moderation.EnsureCanModerate(guild.OwnerID, member, m.data.Guild.Roles); err != nil {
		return 0, 0, err
	}
	return *guildID, guild.OwnerID, nil
}

func (m *Moderation) HandleCommand(cmdData discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
	guildID, _, err := m.ensureAuthorized(e.Client(), e.GuildID(), e.Member())
	if err != nil {
		return err
	}

	action := cmdData.String("action")
	switch action {
	case "delete_message":
		return e.Modal(ui.DeleteMessageModal())
	case "timeout":
		return e.Modal(ui.TimeoutModal())
	case "kick":
		return e.Modal(ui.KickModal())
	case "ban":
		return e.Modal(ui.BanModal())
	case "unban":
		bans, err := e.Client().Rest.GetBans(guildID, 25, 0, 0)
		if err != nil {
			return apperr.Wrap("Failed to fetch banned members.", err)
		}
		if len(bans) == 0 {
			return e.CreateMessage(discord.MessageCreate{
				Embeds: []discord.Embed{ui.ResponseEmbed("There is no banned members in this guild", m.data.Colors.Danger)},
				Flags:  discord.MessageFlagEphemeral,
			})
		}
		return e.Modal(ui.UnbanModal(bans))
	default:
		return apperr.New("Unknown moderation action.")
	}
}

func (m *Moderation) HandleDeleteMessageModal(e *handler.ModalEvent) error {
	if _, _, err := m.ensureAuthorized(e.Client(), e.GuildID(), e.Member()); err != nil {
		return err
	}

	users := e.Data.Users(ui.FieldDeleteUsers)
	if len(users) == 0 {
		return apperr.New("Failed to get selected users input field values")
	}

	limitText := strings.TrimSpace(e.Data.Text(ui.FieldDeleteLimit))
	limit, err := strconv.Atoi(limitText)
	if err != nil || limit < 1 || limit > maxDeleteLimit {
		return apperr.New(fmt.Sprintf("The limit must be a number between 1 and %d", maxDeleteLimit))
	}

	if err := e.DeferCreateMessage(true); err != nil {
		return err
	}

	selectedIDs := make(map[snowflake.ID]struct{}, len(users))
	for _, u := range users {
		selectedIDs[u.ID] = struct{}{}
	}

	channelID := e.Channel().ID()
	messages, err := e.Client().Rest.GetMessages(channelID, 0, 0, 0, limit)
	if err != nil {
		return apperr.NewDeferred("Failed to fetch channel messages.", err)
	}

	cutoff := time.Now().Add(-bulkDeleteMaxAge)
	toDelete := make([]snowflake.ID, 0, len(messages))
	deletedByUser := make(map[snowflake.ID]int, len(selectedIDs))

	for _, msg := range messages {
		if _, match := selectedIDs[msg.Author.ID]; !match {
			continue
		}
		if msg.CreatedAt.Before(cutoff) {
			continue
		}
		toDelete = append(toDelete, msg.ID)
		deletedByUser[msg.Author.ID]++
	}

	if len(toDelete) == 1 {
		if err := e.Client().Rest.DeleteMessage(channelID, toDelete[0]); err != nil {
			return apperr.NewDeferred("Failed to delete message.", err)
		}
	} else if len(toDelete) > 1 {
		if err := e.Client().Rest.BulkDeleteMessages(channelID, toDelete); err != nil {
			return apperr.NewDeferred("Failed to delete messages.", err)
		}
	}

	var successList, failList []string
	for id := range selectedIDs {
		if count := deletedByUser[id]; count > 0 {
			successList = append(successList, fmt.Sprintf("<@%s> (%d)", id, count))
		} else {
			failList = append(failList, fmt.Sprintf("<@%s> (nothing to delete)", id))
		}
	}

	embed := ui.OfficerCuiActionEmbed(e.User(), "Delete message", successList, failList, "", m.data.Colors.Royal)
	_, err = e.UpdateInteractionResponse(discord.MessageUpdate{
		Embeds: &[]discord.Embed{embed},
	})
	return err
}

func (m *Moderation) HandleTimeoutModal(e *handler.ModalEvent) error {
	guildID, ownerID, err := m.ensureAuthorized(e.Client(), e.GuildID(), e.Member())
	if err != nil {
		return err
	}

	users := e.Data.Users(ui.FieldTimeoutUsers)
	durations := e.Data.StringValues(ui.FieldTimeoutDuration)
	reason := e.Data.Text(ui.FieldTimeoutReason)

	if len(users) == 0 || len(durations) == 0 {
		return apperr.New("Failed to get input field values")
	}

	timeoutSeconds, err := strconv.ParseFloat(durations[0], 64)
	if err != nil || timeoutSeconds <= 0 || timeoutSeconds > maxTimeoutSeconds {
		return apperr.New("Failed to convert timeout value to seconds (max 28 days)")
	}

	if err := e.DeferCreateMessage(true); err != nil {
		return err
	}

	until := time.Now().Add(time.Duration(timeoutSeconds * float64(time.Second)))
	audit := auditReason(e.User(), reason, "timeout")

	successList, failList := runPerUser(userIDs(users), ownerID, true, func(id snowflake.ID) error {
		_, err := e.Client().Rest.UpdateMember(guildID, id, discord.MemberUpdate{
			CommunicationDisabledUntil: omit.NewPtr(until),
		}, rest.WithReason(audit))
		return err
	})

	embed := ui.OfficerCuiActionEmbed(e.User(), "Timeout", successList, failList, reason, m.data.Colors.Royal)
	_, err = e.UpdateInteractionResponse(discord.MessageUpdate{
		Embeds: &[]discord.Embed{embed},
	})
	return err
}

func (m *Moderation) HandleKickModal(e *handler.ModalEvent) error {
	guildID, ownerID, err := m.ensureAuthorized(e.Client(), e.GuildID(), e.Member())
	if err != nil {
		return err
	}

	users := e.Data.Users(ui.FieldKickUsers)
	reason := e.Data.Text(ui.FieldKickReason)

	if len(users) == 0 {
		return apperr.New("Failed to get selected users input field values")
	}

	if err := e.DeferCreateMessage(true); err != nil {
		return err
	}

	audit := auditReason(e.User(), reason, "kick")
	successList, failList := runPerUser(userIDs(users), ownerID, true, func(id snowflake.ID) error {
		return e.Client().Rest.RemoveMember(guildID, id, rest.WithReason(audit))
	})

	embed := ui.OfficerCuiActionEmbed(e.User(), "Kick", successList, failList, reason, m.data.Colors.Royal)
	_, err = e.UpdateInteractionResponse(discord.MessageUpdate{
		Embeds: &[]discord.Embed{embed},
	})
	return err
}

func (m *Moderation) HandleBanModal(e *handler.ModalEvent) error {
	guildID, ownerID, err := m.ensureAuthorized(e.Client(), e.GuildID(), e.Member())
	if err != nil {
		return err
	}

	users := e.Data.Users(ui.FieldBanUsers)
	reason := e.Data.Text(ui.FieldBanReason)

	if len(users) == 0 {
		return apperr.New("Failed to get selected users input field values")
	}

	if err := e.DeferCreateMessage(true); err != nil {
		return err
	}

	audit := auditReason(e.User(), reason, "ban")
	successList, failList := runPerUser(userIDs(users), ownerID, true, func(id snowflake.ID) error {
		return e.Client().Rest.AddBan(guildID, id, banDeleteAge, rest.WithReason(audit))
	})

	embed := ui.OfficerCuiActionEmbed(e.User(), "Ban", successList, failList, reason, m.data.Colors.Royal)
	_, err = e.UpdateInteractionResponse(discord.MessageUpdate{
		Embeds: &[]discord.Embed{embed},
	})
	return err
}

func (m *Moderation) HandleUnbanModal(e *handler.ModalEvent) error {
	guildID, ownerID, err := m.ensureAuthorized(e.Client(), e.GuildID(), e.Member())
	if err != nil {
		return err
	}

	rawIDs := e.Data.StringValues(ui.FieldUnbanUsers)
	if len(rawIDs) == 0 {
		return apperr.New("Failed to get selected users input field values")
	}

	ids := make([]snowflake.ID, 0, len(rawIDs))
	for _, raw := range rawIDs {
		id, err := snowflake.Parse(raw)
		if err != nil {
			continue
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return apperr.New("No valid user IDs selected.")
	}

	if err := e.DeferCreateMessage(true); err != nil {
		return err
	}

	successList, failList := runPerUser(ids, ownerID, false, func(id snowflake.ID) error {
		return e.Client().Rest.DeleteBan(guildID, id)
	})

	embed := ui.OfficerCuiActionEmbed(e.User(), "Unban", successList, failList, "", m.data.Colors.Royal)
	_, err = e.UpdateInteractionResponse(discord.MessageUpdate{
		Embeds: &[]discord.Embed{embed},
	})
	return err
}

func userIDs(users []discord.User) []snowflake.ID {
	ids := make([]snowflake.ID, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.ID)
	}
	return ids
}

func auditReason(user discord.User, reason, action string) string {
	text := strings.TrimSpace(reason)
	if text == "" {
		text = fmt.Sprintf("%s apply %s via Bangboo", user.EffectiveName(), action)
	}
	if len(text) > 512 {
		return text[:512]
	}
	return text
}

func runPerUser(ids []snowflake.ID, ownerID snowflake.ID, skipOwner bool, action func(snowflake.ID) error) ([]string, []string) {
	seen := make(map[snowflake.ID]struct{}, len(ids))
	var success, fail []string

	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}

		if skipOwner && id == ownerID {
			fail = append(fail, fmt.Sprintf("<@%s>", id))
			continue
		}

		if err := action(id); err != nil {
			fail = append(fail, fmt.Sprintf("<@%s>", id))
			continue
		}
		success = append(success, fmt.Sprintf("<@%s>", id))
	}

	return success, fail
}
