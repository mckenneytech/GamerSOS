package bot

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
)

func sendMessageToGamerSOS(s *discordgo.Session, guildID string, message string) *discordgo.Message {
	// Find or create the 'gamer-sos' channel
	var sosChannel *discordgo.Channel
	channels, _ := s.GuildChannels(guildID)
	for _, channel := range channels {
		if channel.Name == "gamer-sos" {
			fmt.Println("Found gamer-sos channel")
			sosChannel = channel
			break
		}
	}
	if sosChannel == nil {
		fmt.Println("Creating gamer-sos channel")
		sosChannel, _ = s.GuildChannelCreate(guildID, "gamer-sos", discordgo.ChannelTypeGuildText)
	}

	return sendMessageToChannel(s, sosChannel.ID, message)
}

func sendMessageToChannel(s *discordgo.Session, channelID string, message string) *discordgo.Message {
	fmt.Printf("Sending \"%s\" to %s\n", message, channelID)

	interactableMessage := &discordgo.MessageSend{
		Content: message,
		Components: []discordgo.MessageComponent{
			discordgo.ActionsRow{
				Components: []discordgo.MessageComponent{
					discordgo.Button{
						Label:    "I'm in!",
						Style:    discordgo.SuccessButton,
						CustomID: "accept",
						Emoji: discordgo.ComponentEmoji{
							Name: "🎮",
						},
					},
					discordgo.Button{
						Label:    "Can't make it",
						Style:    discordgo.DangerButton,
						CustomID: "reject",
						Emoji: discordgo.ComponentEmoji{
							Name: "😿",
						},
					},
				},
			},
		},
	}

	chatMessage, err := s.ChannelMessageSendComplex(channelID, interactableMessage)
	if err != nil {
		fmt.Println("Error sending message:", err)
	}

	return chatMessage
}

func sendMessageToUser(s *discordgo.Session, userID string, message string) {
	channel, _ := s.UserChannelCreate(userID)
	fmt.Println("Sending message to user", userID)
	fmt.Println("Channel ID", channel.ID)
	_, _ = s.ChannelMessageSend(channel.ID, message)
}
