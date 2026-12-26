package data

import "github.com/disgoorg/snowflake/v2"

type Guild struct {
	Channels Channels `json:"channels"`
	Roles    Roles    `json:"roles"`
}

type Channels struct {
	Announcement snowflake.ID `json:"announcement"`
	Mousetrap    snowflake.ID `json:"mousetrap"`
}

type Roles struct {
	Apps     snowflake.ID `json:"apps"`
	Kernel   snowflake.ID `json:"kernel"`
	Stf      snowflake.ID `json:"stf"`
	Boosters snowflake.ID `json:"boosters"`
}
