package ui

import (
	"fmt"
	"strings"

	"github.com/disgoorg/disgo/discord"
)

func ResponseEmbed(message string, color int) discord.Embed {
	return discord.NewEmbed().
		WithDescription(message).
		WithColor(color)
}

func OfficerCuiActionEmbed(user discord.User, action string, successList, failList []string, reason string, color int) discord.Embed {
	embed := discord.NewEmbed().
		WithAuthor(user.EffectiveName(), "", user.EffectiveAvatarURL()).
		WithTitle("**Officer Cui's panel**").
		WithColor(color)

	if len(successList) > 0 || len(failList) > 0 {
		var sb strings.Builder
		fmt.Fprintf(&sb, "### %s action!\n", action)
		if len(successList) > 0 {
			sb.WriteString("\n**Success**\n")
			sb.WriteString(strings.Join(successList, "\n"))
		}
		if len(failList) > 0 {
			sb.WriteString("\n**Failed**\n")
			sb.WriteString(strings.Join(failList, "\n"))
		}
		embed = embed.WithDescription(sb.String())
	}

	if reason == "" {
		reason = "-"
	}
	return embed.WithFooterText(fmt.Sprintf("Reason: %s", reason))
}
