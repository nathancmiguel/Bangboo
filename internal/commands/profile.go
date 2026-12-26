package commands

import (
	"fmt"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"

	"github.com/nathancmiguel/Bangboo/internal/data"
	"github.com/nathancmiguel/Bangboo/internal/ui"
)

var ProfileDefinition = discord.SlashCommandCreate{
	Name:        "profile",
	Description: "Displays your or another member's info from guild",
	DescriptionLocalizations: map[discord.Locale]string{
		discord.LocalePortugueseBR: "Mostra as suas informações ou as de outro membro do servidor",
	},
	Contexts: []discord.InteractionContextType{
		discord.InteractionContextTypeGuild,
	},
	Options: []discord.ApplicationCommandOption{
		discord.ApplicationCommandOptionUser{
			Name:        "user",
			Description: "Selected user",
			DescriptionLocalizations: map[discord.Locale]string{
				discord.LocalePortugueseBR: "Usuário selecionado",
			},
			Required: false,
		},
	},
}

func Profile(appData *data.Data) handler.SlashCommandHandler {
	return func(cmdData discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
		if err := e.DeferCreateMessage(false); err != nil {
			return err
		}

		user, ok := cmdData.OptUser("user")
		if !ok {
			user = e.User()
		}

		unix := user.CreatedAt().Unix()
		var msg string
		if e.Locale() == discord.LocalePortugueseBR {
			msg = fmt.Sprintf("**%s** criou a conta <t:%d:R> em um(a) <t:%d:F>", user.Username, unix, unix)
		} else {
			msg = fmt.Sprintf("**%s**'s account was created <t:%d:R> on <t:%d:F>", user.Username, unix, unix)
		}

		embed := ui.ResponseEmbed(msg, appData.Colors.Green)
		_, err := e.UpdateInteractionResponse(discord.MessageUpdate{
			Embeds: &[]discord.Embed{embed},
		})
		return err
	}
}
