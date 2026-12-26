package bot

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/cache"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/gateway"
	"github.com/disgoorg/disgo/handler"

	"github.com/nathancmiguel/Bangboo/internal/commands"
	"github.com/nathancmiguel/Bangboo/internal/config"
	"github.com/nathancmiguel/Bangboo/internal/data"
	"github.com/nathancmiguel/Bangboo/internal/events"
	"github.com/nathancmiguel/Bangboo/internal/middleware"
	"github.com/nathancmiguel/Bangboo/internal/services/automod"
	"github.com/nathancmiguel/Bangboo/internal/services/global"
	"github.com/nathancmiguel/Bangboo/internal/ui"
)

type Bot struct {
	client   *bot.Client
	cfg      *config.Config
	data     *data.Data
	logger   *slog.Logger
	commands []discord.ApplicationCommandCreate
}

func New(cfg *config.Config, appData *data.Data, logger *slog.Logger) (*Bot, error) {
	globalSvc, err := global.NewService("assets", logger)
	if err != nil {
		return nil, fmt.Errorf("initialize global card service: %w", err)
	}
	automodSvc := automod.NewService(appData, logger)
	mod := commands.NewModeration(appData)

	r := handler.New()
	r.Use(middleware.InteractionError(appData, logger))

	// Slash commands
	r.SlashCommand("/profile", commands.Profile(appData))
	r.SlashCommand("/fab", commands.Fab(appData))
	r.SlashCommand("/social", commands.Social(appData))
	r.SlashCommand("/moderate", mod.HandleCommand)

	// PARA DESREGISTRAR /cardtest EM PRODUÇÃO:
	// Comente (ou remova) as 2 linhas marcadas com [TEST] abaixo.
	// Na próxima inicialização, SetGlobalCommands sobrescreve a lista global
	// no Discord e remove automaticamente qualquer comando que não esteja nela.
	//r.SlashCommand("/cardtest", commands.CardTest(globalSvc)) // [TEST]

	// Modal submissions
	r.Modal("/"+ui.ModalDeleteMessageID, mod.HandleDeleteMessageModal)
	r.Modal("/"+ui.ModalTimeoutID, mod.HandleTimeoutModal)
	r.Modal("/"+ui.ModalKickID, mod.HandleKickModal)
	r.Modal("/"+ui.ModalBanID, mod.HandleBanModal)
	r.Modal("/"+ui.ModalUnbanID, mod.HandleUnbanModal)

	cmds := []discord.ApplicationCommandCreate{
		commands.ProfileDefinition,
		commands.FabDefinition,
		commands.SocialDefinition,
		commands.ModerateDefinition,
		//commands.CardTestDefinition, // [TEST]
	}

	eventListener := events.NewListener(appData, globalSvc, automodSvc, logger)

	client, err := disgo.New(cfg.BotToken,
		bot.WithLogger(logger),
		bot.WithGatewayConfigOpts(
			gateway.WithIntents(
				gateway.IntentGuilds,
				gateway.IntentGuildMembers,
				gateway.IntentGuildModeration,
				gateway.IntentGuildMessages,
				gateway.IntentMessageContent,
			),
		),
		bot.WithCacheConfigOpts(
			cache.WithCaches(cache.FlagGuilds|cache.FlagMembers),
		),
		bot.WithEventListeners(r, eventListener),
	)
	if err != nil {
		return nil, fmt.Errorf("create discord client: %w", err)
	}

	return &Bot{
		client:   client,
		cfg:      cfg,
		data:     appData,
		logger:   logger,
		commands: cmds,
	}, nil
}

func (b *Bot) Start(ctx context.Context) error {
	if err := b.client.OpenGateway(ctx); err != nil {
		return fmt.Errorf("open gateway: %w", err)
	}

	if _, err := b.client.Rest.SetGlobalCommands(b.client.ApplicationID, b.commands); err != nil {
		return fmt.Errorf("register global commands: %w", err)
	}

	b.logger.Info("bot started successfully", slog.Int("commands", len(b.commands)))
	return nil
}

func (b *Bot) Close(ctx context.Context) {
	b.client.Close(ctx)
	b.logger.Info("bot stopped")
}
