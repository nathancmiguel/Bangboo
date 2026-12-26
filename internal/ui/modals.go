package ui

import (
	"github.com/disgoorg/disgo/discord"
)

const (
	ModalDeleteMessageID = "/modal/moderate/delete-message"
	ModalTimeoutID       = "/modal/moderate/timeout"
	ModalKickID          = "/modal/moderate/kick"
	ModalBanID           = "/modal/moderate/ban"
	ModalUnbanID         = "/modal/moderate/unban"

	FieldDeleteUsers = "delete-message-users"
	FieldDeleteLimit = "delete-message-limit"

	FieldTimeoutUsers    = "timeout-users"
	FieldTimeoutDuration = "timeout-duration"
	FieldTimeoutReason   = "timeout-reason"

	FieldKickUsers  = "kick-users"
	FieldKickReason = "kick-reason"

	FieldBanUsers  = "ban-users"
	FieldBanReason = "ban-reason"

	FieldUnbanUsers = "unban-users"
)

const warningText = "# Warning\nBangboo will automatically filter and remove the guild owner and moderators if any are selected."

func DeleteMessageModal() discord.ModalCreate {
	return discord.ModalCreate{
		CustomID: ModalDeleteMessageID,
		Title:    "Delete messages",
		Components: []discord.LayoutComponent{
			discord.NewTextDisplay(warningText),
			discord.NewLabel("User(s)",
				discord.NewUserSelectMenu(FieldDeleteUsers, "Select at least one user").
					WithMinValues(1).
					WithMaxValues(10).
					WithRequired(true),
			),
			discord.NewLabel("Limit",
				discord.NewShortTextInput(FieldDeleteLimit).
					WithPlaceholder("Numbers from 1 to 100").
					WithMinLength(1).
					WithMaxLength(3).
					WithRequired(true).
					WithValue("1"),
			),
		},
	}
}

func TimeoutModal() discord.ModalCreate {
	return discord.ModalCreate{
		CustomID: ModalTimeoutID,
		Title:    "Timeout user(s)",
		Components: []discord.LayoutComponent{
			discord.NewTextDisplay(warningText),
			discord.NewLabel("User(s)",
				discord.NewUserSelectMenu(FieldTimeoutUsers, "Select at least one user").
					WithMinValues(1).
					WithMaxValues(10).
					WithRequired(true),
			),
			discord.NewLabel("Duration",
				discord.NewStringSelectMenu(FieldTimeoutDuration, "Timeout duration",
					discord.NewStringSelectMenuOption("60 seconds", "60"),
					discord.NewStringSelectMenuOption("5 minutes", "300"),
					discord.NewStringSelectMenuOption("10 minutes", "600"),
					discord.NewStringSelectMenuOption("1 hour", "3600"),
					discord.NewStringSelectMenuOption("1 day", "86400"),
				).
					WithMinValues(1).
					WithMaxValues(1).
					WithRequired(true),
			),
			discord.NewLabel("Reason",
				discord.NewShortTextInput(FieldTimeoutReason).
					WithPlaceholder("Visible in audit logs").
					WithRequired(false),
			),
		},
	}
}

func KickModal() discord.ModalCreate {
	return discord.ModalCreate{
		CustomID: ModalKickID,
		Title:    "Kick user(s)",
		Components: []discord.LayoutComponent{
			discord.NewTextDisplay(warningText),
			discord.NewLabel("User(s)",
				discord.NewUserSelectMenu(FieldKickUsers, "Select at least one user").
					WithMinValues(1).
					WithMaxValues(10).
					WithRequired(true),
			),
			discord.NewLabel("Reason",
				discord.NewShortTextInput(FieldKickReason).
					WithPlaceholder("Visible in audit logs").
					WithRequired(false),
			),
		},
	}
}

func BanModal() discord.ModalCreate {
	return discord.ModalCreate{
		CustomID: ModalBanID,
		Title:    "Ban user(s)",
		Components: []discord.LayoutComponent{
			discord.NewTextDisplay(warningText),
			discord.NewLabel("User(s)",
				discord.NewUserSelectMenu(FieldBanUsers, "Select at least one user").
					WithMinValues(1).
					WithMaxValues(10).
					WithRequired(true),
			),
			discord.NewLabel("Reason",
				discord.NewShortTextInput(FieldBanReason).
					WithPlaceholder("Visible in audit logs").
					WithRequired(false),
			),
		},
	}
}

func UnbanModal(bans []discord.Ban) discord.ModalCreate {
	options := make([]discord.StringSelectMenuOption, 0, len(bans))
	for _, b := range bans {
		opt := discord.NewStringSelectMenuOption(b.User.EffectiveName(), b.User.ID.String())
		if b.Reason != nil && *b.Reason != "" {
			opt = opt.WithDescription(truncate(*b.Reason, 100))
		}
		options = append(options, opt)
	}

	maxVals := len(options)
	if maxVals > 10 {
		maxVals = 10
	}

	return discord.ModalCreate{
		CustomID: ModalUnbanID,
		Title:    "Unban user(s)",
		Components: []discord.LayoutComponent{
			discord.NewLabel("User(s)",
				discord.NewStringSelectMenu(FieldUnbanUsers, "Select at least one user", options...).
					WithMinValues(1).
					WithMaxValues(maxVals).
					WithRequired(true),
			),
		},
	}
}

// truncate limits s to max characters (Discord rejects longer option descriptions).
func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "…"
}
