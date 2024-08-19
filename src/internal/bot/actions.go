package bot

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
)

func sendMessageToGamerSOS(s *discordgo.Session, guildID string, message string) {
	// Find or create the 'gamer-sos' channel
	var sosChannel *discordgo.Channel
	channels, _ := s.GuildChannels(guildID)
	for _, channel := range channels {
		if channel.Name == "gamer-sos" {
			sosChannel = channel
			break
		}
	}
	if sosChannel == nil {
		sosChannel, _ = s.GuildChannelCreate(guildID, "gamer-sos", discordgo.ChannelTypeGuildText)
	}

	sendMessageToChannel(s, sosChannel.ID, message)
}

func sendMessageToChannel(s *discordgo.Session, channelID string, message string) {
	_, _ = s.ChannelMessageSend(channelID, message)
}

func sendMessageToUser(s *discordgo.Session, userID string, message string) {
	channel, _ := s.UserChannelCreate(userID)
	fmt.Println("Sending message to user", userID)
	fmt.Println("Channel ID", channel.ID)
	_, _ = s.ChannelMessageSend(channel.ID, message)
}
