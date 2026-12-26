package commands

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"

	"github.com/nathancmiguel/Bangboo/internal/data"
	"github.com/nathancmiguel/Bangboo/internal/ui"
)

var SocialDefinition = discord.SlashCommandCreate{
	Name:        "social",
	Description: "Social media",
	DescriptionLocalizations: map[discord.Locale]string{
		discord.LocalePortugueseBR: "Redes sociais",
	},
}

func Social(appData *data.Data) handler.SlashCommandHandler {
	return func(_ discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
		components, err := ui.SocialComponents(appData)
		if err != nil {
			return err
		}

		return e.CreateMessage(discord.MessageCreate{
			Flags:      discord.MessageFlagIsComponentsV2 | discord.MessageFlagEphemeral,
			Components: components,
		})
	}
}
