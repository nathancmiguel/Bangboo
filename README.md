# Bangboo Discord Bot

A Discord bot built with **Go**, [DisGo](https://github.com/disgoorg/disgo) and [gogpu/gg](https://github.com/gogpu/gg), hosted on [Discloud](https://discloud.com).

Hi, I’m @NathanMiguel, and I’m developing a bot to help me moderate my community and streamline some tasks.

## Features

- `/ping`: health check command that replies with `pong`
- `/moderate`: delete messages, timeout, kick, ban and unban members through modals (staff only)
- `/profile`: show when your (or another member's) account was created (`pt-BR` localized)
- `/fab` and `/social`: Components V2 panels with links to my Fab store and social media
- Welcome, goodbye, boost and ban cards (`2800x560` PNG) drawn in pure Go with `gogpu/gg`
- Booster role kept in sync with server boosts
- Mousetrap automod: anyone who posts in the trap channel is banned (long-time members are warned by DM and automatically unbanned)
- Error middleware for interactions (ephemeral red embed with `action_x` emoji) and gateway events, logged with `log/slog`

## Requirements

- [Git](https://git-scm.com)
- [Go 1.27+](https://go.dev/dl/)
- [Docker](https://www.docker.com/) (optional, to test the image used on Discloud)

## Configuration

Copy `.env.example` to `.env` and fill in your tokens:

```env
BOT_TOKEN=your_discord_bot_token
DISCLOUD_TOKEN=
GEMINI_API_KEY=
```

`.env` is ignored by git. In production/Docker, variables can be injected directly into the environment (`godotenv` ignores a missing `.env` file).

Server data lives in `data/`:

- `guild.json`: announcement and mousetrap channels, staff (`kernel`, `stf`) and booster roles
- `colors.json`, `emojis.json`, `fab.json`, `social.json`: embed colors, custom emoji IDs and links

Images and fonts used by the member cards live in `assets/` (`cards/`, `fonts/`, `member/`).

> Make sure **Server Members Intent** and **Message Content Intent** are enabled in the Discord Developer Portal.

## Project Structure

```text
cmd/
  bot/main.go                 # Entrypoint, config/data loading, graceful shutdown
internal/
  apperr/                     # User-facing BotError and error embed builder
  bot/                        # DisGo client wiring, intents, caches, routes
  commands/                   # Slash commands and modal responders
  config/                     # .env + typed env config (godotenv + caarlos0/env)
  data/                       # Typed JSON loaders (colors, emojis, guild, fab, socials)
  events/                     # Gateway event listeners (ready, member, ban, message)
  middleware/                 # Error & panic recovery middleware for interactions/events
  services/
    automod/                  # Mousetrap anti-spam service
    global/                   # Member card PNG generator (gogpu/gg)
    moderation/               # Staff permission policy
  ui/                         # Embeds, Components V2 panels, and modal builders
assets/                       # Card backgrounds, fonts, default avatar
data/                         # Guild JSON configuration
```

## Scripts

- `go run ./cmd/bot`: run the bot
- `go build ./...`: compile all packages
- `go vet ./...`: run static analysis
- `go test ./...`: run tests
- `docker build -t bangboo .`: build the Docker image used on Discloud

## Deploy on Discloud

The app runs from the multi-stage `Dockerfile` (`MAIN=Dockerfile` in `discloud.config`). Upload the repository root; `.discloudignore` leaves out local secrets (`.env`), git metadata, IDE folders, `assets/icons`, and `assets/figma`.

## Third-Party Libraries

- [disgoorg/disgo](https://github.com/disgoorg/disgo)
- [gogpu/gg](https://github.com/gogpu/gg)
- [joho/godotenv](https://github.com/joho/godotenv)
- [caarlos0/env](https://github.com/caarlos0/env)
