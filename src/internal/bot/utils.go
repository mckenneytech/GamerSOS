package bot

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
)

func FindRoleByName(s *discordgo.Session, guildID string, name string) (*discordgo.Role, error) {
	roles, err := s.GuildRoles(guildID)
	if err != nil {
		return nil, err
	}

	for _, role := range roles {
		if role.Name == name {
			return role, nil
		}
	}

	return nil, fmt.Errorf("role not found")
}

func FindOrCreateVoiceChannelByName(s *discordgo.Session, guildID string, name string) (*discordgo.Channel, error) {
	channels, err := s.GuildChannels(guildID)
	if err != nil {
		return nil, err
	}

	for _, channel := range channels {
		if channel.Name == name {
			return channel, nil
		}
	}

	return s.GuildChannelCreate(guildID, name, discordgo.ChannelTypeGuildVoice)
}

func FindOrCreateTextChannelByName(s *discordgo.Session, guildID string, name string) (*discordgo.Channel, error) {
	channels, err := s.GuildChannels(guildID)
	if err != nil {
		return nil, err
	}

	for _, channel := range channels {
		if channel.Name == name {
			return channel, nil
		}
	}

	return s.GuildChannelCreate(guildID, name, discordgo.ChannelTypeGuildText)
}
