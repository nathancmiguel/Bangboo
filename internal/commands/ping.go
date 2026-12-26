package commands

import (
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"
)

var PingDefinition = discord.SlashCommandCreate{
	Name:        "ping",
	Description: "Responde com pong!",
}

func Ping(_ discord.SlashCommandInteractionData, e *handler.CommandEvent) error {
	return e.CreateMessage(discord.MessageCreate{
		Content: "pong",
	})
}
