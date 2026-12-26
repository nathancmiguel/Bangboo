package data

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// HexColor parses a hex color string (e.g. "0x2B2D31" or "#2B2D31") into an int
// suitable for discord.Embed.Color.
type HexColor int

func (c *HexColor) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	trimmed := strings.TrimSpace(raw)
	trimmed = strings.TrimPrefix(trimmed, "0x")
	trimmed = strings.TrimPrefix(trimmed, "0X")
	trimmed = strings.TrimPrefix(trimmed, "#")

	value, err := strconv.ParseInt(trimmed, 16, 32)
	if err != nil {
		return fmt.Errorf("invalid hex color %q: %w", raw, err)
	}

	*c = HexColor(value)
	return nil
}

// Colors holds RGB embed colors as ints ready to pass to discord.Embed.Color.
type Colors struct {
	Default int

	Primary   int
	Secondary int
	Success   int
	Danger    int
	Warning   int

	Azoxo   int
	Green   int
	Yellow  int
	Fuchsia int
	Magic   int

	Developer  int
	Balance    int
	Brilliance int
	Nitro      int
	Bravery    int
	Royal      int
}

type colorsFile struct {
	Colors struct {
		Default HexColor `json:"default"`

		Primary   HexColor `json:"primary"`
		Secondary HexColor `json:"secondary"`
		Success   HexColor `json:"success"`
		Danger    HexColor `json:"danger"`
		Warning   HexColor `json:"warning"`

		Azoxo   HexColor `json:"azoxo"`
		Green   HexColor `json:"green"`
		Yellow  HexColor `json:"yellow"`
		Fuchsia HexColor `json:"fuchsia"`
		Magic   HexColor `json:"magic"`

		Developer  HexColor `json:"developer"`
		Balance    HexColor `json:"balance"`
		Brilliance HexColor `json:"brilliance"`
		Nitro      HexColor `json:"nitro"`
		Bravery    HexColor `json:"bravery"`
		Royal      HexColor `json:"royal"`
	} `json:"colors"`
}

func loadColors(path string) (Colors, error) {
	file, err := loadJSON[colorsFile](path)
	if err != nil {
		return Colors{}, err
	}

	c := file.Colors
	return Colors{
		Default:    int(c.Default),
		Primary:    int(c.Primary),
		Secondary:  int(c.Secondary),
		Success:    int(c.Success),
		Danger:     int(c.Danger),
		Warning:    int(c.Warning),
		Azoxo:      int(c.Azoxo),
		Green:      int(c.Green),
		Yellow:     int(c.Yellow),
		Fuchsia:    int(c.Fuchsia),
		Magic:      int(c.Magic),
		Developer:  int(c.Developer),
		Balance:    int(c.Balance),
		Brilliance: int(c.Brilliance),
		Nitro:      int(c.Nitro),
		Bravery:    int(c.Bravery),
		Royal:      int(c.Royal),
	}, nil
}
