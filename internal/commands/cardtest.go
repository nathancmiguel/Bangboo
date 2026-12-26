package commands

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"

	"github.com/nathancmiguel/Bangboo/internal/apperr"
	"github.com/nathancmiguel/Bangboo/internal/services/global"
)

var CardTestDefinition = discord.SlashCommandCreate{
	Name:        "cardtest",
	Description: "Generate a test member card using your profile info",
	DescriptionLocalizations: map[discord.Locale]string{
		discord.LocalePortugueseBR: "Gera um card de teste usando suas informações",
	},
	Options: []discord.ApplicationCommandOption{
		discord.ApplicationCommandOptionString{
			Name:        "type",
			Description: "Card type to preview",
			DescriptionLocalizations: map[discord.Locale]string{
				discord.LocalePortugueseBR: "Tipo de card para testar",
			},
			Required: false,
			Choices: []discord.ApplicationCommandOptionChoiceString{
				{Name: "join", Value: "join"},
				{Name: "leave", Value: "leave"},
				{Name: "boost", Value: "boost"},
				{Name: "mod", Value: "mod"},
			},
		},
	},
}

func CardTest(globalSvc *global.Service) handler.SlashCommandHandler {
	return func(cmdData discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
		if err := e.DeferCreateMessage(false); err != nil {
			return err
		}

		eventType := global.EventJoin
		if raw, ok := cmdData.OptString("type"); ok {
			switch raw {
			case "leave":
				eventType = global.EventLeave
			case "boost":
				eventType = global.EventBoost
			case "mod":
				eventType = global.EventMod
			}
		}

		ctx, cancel := context.WithTimeout(e.Ctx, 15*time.Second)
		defer cancel()

		png, err := globalSvc.GenerateCard(ctx, e.User(), eventType)
		if err != nil {
			return apperr.NewDeferred("Failed to generate test card.", err)
		}

		content := fmt.Sprintf("<t:%d:F>", time.Now().Unix())
		_, err = e.UpdateInteractionResponse(discord.MessageUpdate{
			Content: &content,
			Files:   []*discord.File{discord.NewFile("card.png", "", bytes.NewReader(png))},
		})
		return err
	}
}
