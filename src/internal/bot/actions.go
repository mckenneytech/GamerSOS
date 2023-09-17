package bot

import "github.com/bwmarrin/discordgo"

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

	sendMessageToChannel(s, sosChannel.ID, message+" Testing")
}

func sendMessageToChannel(s *discordgo.Session, channelID string, message string) {
	_, _ = s.ChannelMessageSend(channelID, message)
}
