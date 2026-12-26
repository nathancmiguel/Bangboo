package moderation

import (
	"slices"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/snowflake/v2"

	"github.com/nathancmiguel/Bangboo/internal/apperr"
	"github.com/nathancmiguel/Bangboo/internal/data"
)

// CanModerate returns true if the user is the guild owner, has Administrator,
// or holds one of the allowed staff role IDs (kernel/stf from guild.json).
func CanModerate(isOwner, isAdmin bool, memberRoleIDs []snowflake.ID, allowedRoleIDs []snowflake.ID) bool {
	if isOwner || isAdmin {
		return true
	}
	for _, roleID := range memberRoleIDs {
		if slices.Contains(allowedRoleIDs, roleID) {
			return true
		}
	}
	return false
}

// AllowedRoles returns the staff role IDs configured in guild.json.
func AllowedRoles(roles data.Roles) []snowflake.ID {
	return []snowflake.ID{roles.Kernel, roles.Stf}
}

// EnsureCanModerate validates that the interacting member can execute moderation commands.
func EnsureCanModerate(guildOwnerID snowflake.ID, member *discord.ResolvedMember, roles data.Roles) error {
	if member == nil {
		return apperr.New("This command can only be used in a server.")
	}

	isOwner := guildOwnerID == member.User.ID
	isAdmin := member.Permissions.Has(discord.PermissionAdministrator)
	allowed := AllowedRoles(roles)

	if !CanModerate(isOwner, isAdmin, member.RoleIDs, allowed) {
		return apperr.New("You don't have a moderator role in this server.")
	}
	return nil
}
