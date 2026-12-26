package data

import (
	"fmt"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"
)

// Emoji represents a Discord custom emoji ready for interaction responses
// (via String/Mention) and message components (via Component).
type Emoji struct {
	Name     string
	ID       snowflake.ID
	Animated bool
	Mention  string
}

func newEmoji(name string, id snowflake.ID, animated bool) Emoji {
	prefix := ""
	if animated {
		prefix = "a"
	}
	return Emoji{
		Name:     name,
		ID:       id,
		Animated: animated,
		Mention:  fmt.Sprintf("<%s:%s:%s>", prefix, name, id.String()),
	}
}

func (e Emoji) String() string {
	return e.Mention
}

func (e Emoji) Component() discord.ComponentEmoji {
	return discord.ComponentEmoji{
		ID:       e.ID,
		Name:     e.Name,
		Animated: e.Animated,
	}
}

type Emojis struct {
	Static   map[string]Emoji
	Animated map[string]Emoji
}

func (e Emojis) Get(name string) (Emoji, bool) {
	if emoji, ok := e.Static[name]; ok {
		return emoji, true
	}
	emoji, ok := e.Animated[name]
	return emoji, ok
}

type emojisFile struct {
	Static   map[string]snowflake.ID `json:"static"`
	Animated map[string]snowflake.ID `json:"animated"`
}

func loadEmojis(path string) (Emojis, error) {
	file, err := loadJSON[emojisFile](path)
	if err != nil {
		return Emojis{}, err
	}

	result := Emojis{
		Static:   make(map[string]Emoji, len(file.Static)),
		Animated: make(map[string]Emoji, len(file.Animated)),
	}

	for name, id := range file.Static {
		result.Static[name] = newEmoji(name, id, false)
	}
	for name, id := range file.Animated {
		result.Animated[name] = newEmoji(name, id, true)
	}

	return result, nil
}
