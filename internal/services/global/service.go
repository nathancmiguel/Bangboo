package global

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/gogpu/gg"
	"github.com/gogpu/gg/text"
	"golang.org/x/image/draw"
)

type MemberEvent int

const (
	EventJoin MemberEvent = iota
	EventBoost
	EventLeave
	EventMod
)

const (
	canvasWidth  = 2800
	canvasHeight = 560
	avatarSize   = 400
	avatarX      = 5.0
	avatarY      = 160.0
	nameX        = 530.0
	nameY        = 297.0
	usernameX    = 530.0
	usernameY    = 452.0
)

type Service struct {
	defaultAvatar image.Image
	backgrounds   map[MemberEvent]*gg.ImageBuf
	fredokaFace   text.Face
	robotoFace    text.Face
	httpClient    *http.Client
	logger        *slog.Logger
}

func NewService(assetsDir string, logger *slog.Logger) (*Service, error) {
	defaultAvatar, err := loadStdImage(filepath.Join(assetsDir, "member", "default_avatar.png"))
	if err != nil {
		return nil, err
	}

	bgNew, err := gg.LoadImage(filepath.Join(assetsDir, "cards", "card-new.png"))
	if err != nil {
		return nil, fmt.Errorf("load card-new.png: %w", err)
	}
	bgBoost, err := gg.LoadImage(filepath.Join(assetsDir, "cards", "card-boost.png"))
	if err != nil {
		return nil, fmt.Errorf("load card-boost.png: %w", err)
	}
	bgLeft, err := gg.LoadImage(filepath.Join(assetsDir, "cards", "card-left.png"))
	if err != nil {
		return nil, fmt.Errorf("load card-left.png: %w", err)
	}
	bgMod, err := gg.LoadImage(filepath.Join(assetsDir, "cards", "card-mod.png"))
	if err != nil {
		return nil, fmt.Errorf("load card-mod.png: %w", err)
	}

	fredokaSource, err := loadFontSource(filepath.Join(assetsDir, "fonts", "Fredoka-Medium.ttf"))
	if err != nil {
		return nil, err
	}
	robotoSource, err := loadFontSource(filepath.Join(assetsDir, "fonts", "Roboto-Medium.ttf"))
	if err != nil {
		return nil, err
	}

	return &Service{
		defaultAvatar: defaultAvatar,
		backgrounds: map[MemberEvent]*gg.ImageBuf{
			EventJoin:  bgNew,
			EventBoost: bgBoost,
			EventLeave: bgLeft,
			EventMod:   bgMod,
		},
		fredokaFace: fredokaSource.Face(200),
		robotoFace:  robotoSource.Face(96),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		logger: logger,
	}, nil
}

// GenerateCard renders a 2800x560 PNG member card for join/leave/boost/mod events.
func (s *Service) GenerateCard(ctx context.Context, user discord.User, eventType MemberEvent) ([]byte, error) {
	avatarImg := s.loadAvatar(ctx, user)
	avatarBuf := gg.ImageBufFromImage(resizeSquare(avatarImg, avatarSize))

	dc := gg.NewContext(canvasWidth, canvasHeight)
	defer dc.Close()

	bg, ok := s.backgrounds[eventType]
	if !ok {
		bg = s.backgrounds[EventMod]
	}
	dc.DrawImage(bg, 0, 0)

	// Draw circular avatar matching C# layout (x=5, y=160, size=400).
	dc.DrawImageCircular(
		avatarBuf,
		avatarX+avatarSize/2.0,
		avatarY+avatarSize/2.0,
		avatarSize/2.0,
	)

	displayName := user.EffectiveName()
	if displayName == "" {
		displayName = user.Username
	}

	dc.SetRGB(1, 1, 1)
	dc.SetFont(s.fredokaFace)
	dc.DrawString(displayName, nameX, nameY)

	dc.SetFont(s.robotoFace)
	dc.DrawString("@"+user.Username, usernameX, usernameY)

	var buf bytes.Buffer
	if err := dc.EncodePNG(&buf); err != nil {
		return nil, fmt.Errorf("encode card PNG: %w", err)
	}
	return buf.Bytes(), nil
}

func (s *Service) loadAvatar(ctx context.Context, user discord.User) image.Image {
	avatarURL := user.AvatarURL(discord.WithFormat(discord.FileFormatPNG), discord.WithSize(512))
	if avatarURL == nil {
		return s.defaultAvatar
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, *avatarURL, nil)
	if err != nil {
		s.logger.Error("failed to build avatar request", slog.Any("error", err), slog.Uint64("user_id", uint64(user.ID)))
		return s.defaultAvatar
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		s.logger.Error("failed to download avatar", slog.Any("error", err), slog.Uint64("user_id", uint64(user.ID)))
		return s.defaultAvatar
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		s.logger.Error("avatar download returned non-200 status", slog.Int("status", resp.StatusCode), slog.Uint64("user_id", uint64(user.ID)))
		return s.defaultAvatar
	}

	// Read full body before decoding to avoid truncated images.
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		s.logger.Error("failed to read avatar bytes", slog.Any("error", err), slog.Uint64("user_id", uint64(user.ID)))
		return s.defaultAvatar
	}

	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		s.logger.Error("failed to decode avatar image", slog.Any("error", err), slog.Uint64("user_id", uint64(user.ID)))
		return s.defaultAvatar
	}
	return img
}

func resizeSquare(src image.Image, targetSize int) image.Image {
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	side := min(w, h)
	x0 := bounds.Min.X + (w-side)/2
	y0 := bounds.Min.Y + (h-side)/2
	srcRect := image.Rect(x0, y0, x0+side, y0+side)

	dst := image.NewRGBA(image.Rect(0, 0, targetSize, targetSize))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, srcRect, draw.Over, nil)
	return dst
}

func loadStdImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open image %s: %w", path, err)
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decode image %s: %w", path, err)
	}
	return img, nil
}

func loadFontSource(path string) (*text.FontSource, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read font %s: %w", path, err)
	}
	src, err := text.NewFontSource(raw)
	if err != nil {
		return nil, fmt.Errorf("parse font %s: %w", path, err)
	}
	return src, nil
}
