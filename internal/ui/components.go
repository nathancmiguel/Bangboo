package ui

import (
	"github.com/disgoorg/disgo/discord"

	"github.com/nathancmiguel/Bangboo/internal/apperr"
	"github.com/nathancmiguel/Bangboo/internal/data"
)

func FabComponents(appData *data.Data) ([]discord.LayoutComponent, error) {
	engine := appData.Fab["engine_user_setings"]
	ip := appData.Fab["internet_protocol"]

	if engine.ProductURL == "" || engine.DocURL == "" || engine.ProductDesc == "" {
		return nil, apperr.New("Fab configuration for 'engine_user_setings' is incomplete.")
	}
	if ip.ProductURL == "" || ip.DocURL == "" || ip.ProductDesc == "" {
		return nil, apperr.New("Fab configuration for 'internet_protocol' is incomplete.")
	}

	fEmoji, _ := appData.Emojis.Get("icons_f")
	dEmoji, _ := appData.Emojis.Get("icons_d")

	engineRow := discord.NewActionRow(
		discord.NewLinkButton("Engine User Settings", engine.ProductURL).WithEmoji(fEmoji.Component()),
		discord.NewLinkButton("Documentation", engine.DocURL).WithEmoji(dEmoji.Component()),
	)
	ipRow := discord.NewActionRow(
		discord.NewLinkButton("Internet Protocol", ip.ProductURL).WithEmoji(fEmoji.Component()),
		discord.NewLinkButton("Documentation", ip.DocURL).WithEmoji(dEmoji.Component()),
	)

	container := discord.NewContainer(
		discord.NewTextDisplay("### CHECK OUT MY FAB PRODUCTS"),
		discord.NewSmallSeparator(),
		engineRow,
		discord.NewTextDisplay(engine.ProductDesc),
		discord.NewSmallSeparator(),
		ipRow,
		discord.NewTextDisplay(ip.ProductDesc),
	).WithAccentColor(appData.Colors.Green)

	return []discord.LayoutComponent{container}, nil
}

func SocialComponents(appData *data.Data) ([]discord.LayoutComponent, error) {
	links := appData.Socials
	if links.Portfolio == "" || links.YouTube == "" || links.Instagram == "" || links.GitHub == "" || links.X == "" || links.Fab == "" {
		return nil, apperr.New("Social links configuration is incomplete.")
	}

	pEmoji, _ := appData.Emojis.Get("icons_p")
	ytEmoji, _ := appData.Emojis.Get("icons_youtube")
	igEmoji, _ := appData.Emojis.Get("icons_instagram")
	ghEmoji, _ := appData.Emojis.Get("icons_github")
	xEmoji, _ := appData.Emojis.Get("icons_x")
	fEmoji, _ := appData.Emojis.Get("icons_f")

	socialRow := discord.NewActionRow(
		discord.NewLinkButton("Portfolio", links.Portfolio).WithEmoji(pEmoji.Component()),
		discord.NewLinkButton("Youtube", links.YouTube).WithEmoji(ytEmoji.Component()),
		discord.NewLinkButton("Instagram", links.Instagram).WithEmoji(igEmoji.Component()),
		discord.NewLinkButton("Github", links.GitHub).WithEmoji(ghEmoji.Component()),
		discord.NewLinkButton("X/Twitter", links.X).WithEmoji(xEmoji.Component()),
	)

	fabRow := discord.NewActionRow(
		discord.NewLinkButton("Fab", links.Fab).WithEmoji(fEmoji.Component()),
	)

	container := discord.NewContainer(
		discord.NewTextDisplay("## FOLLOW ME ON SOCIAL MEDIA"),
		discord.NewSmallSeparator(),
		socialRow,
		discord.NewLargeSeparator().WithDivider(true),
		discord.NewTextDisplay("## VISIT MY FAB STORE"),
		fabRow,
	).WithAccentColor(appData.Colors.Success)

	return []discord.LayoutComponent{container}, nil
}
