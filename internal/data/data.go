package data

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Data struct {
	Colors  Colors
	Emojis  Emojis
	Guild   Guild
	Fab     Fab
	Socials Socials
}

func Load(dir string) (*Data, error) {
	colors, err := loadColors(filepath.Join(dir, "colors.json"))
	if err != nil {
		return nil, err
	}

	emojis, err := loadEmojis(filepath.Join(dir, "emojis.json"))
	if err != nil {
		return nil, err
	}

	guild, err := loadJSON[Guild](filepath.Join(dir, "guild.json"))
	if err != nil {
		return nil, err
	}

	fab, err := loadJSON[Fab](filepath.Join(dir, "fab.json"))
	if err != nil {
		return nil, err
	}

	socialsFile, err := loadJSON[socialsFile](filepath.Join(dir, "social.json"))
	if err != nil {
		return nil, err
	}

	return &Data{
		Colors:  colors,
		Emojis:  emojis,
		Guild:   guild,
		Fab:     fab,
		Socials: socialsFile.Socials,
	}, nil
}

func loadJSON[T any](path string) (T, error) {
	var zero T

	raw, err := os.ReadFile(path)
	if err != nil {
		return zero, fmt.Errorf("read %s: %w", path, err)
	}

	var value T
	if err := json.Unmarshal(raw, &value); err != nil {
		return zero, fmt.Errorf("parse %s: %w", path, err)
	}

	return value, nil
}
