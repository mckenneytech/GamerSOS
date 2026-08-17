package bot

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
)

func sendMessageToGamerSOS(s *discordgo.Session, guildID string, message string) *discordgo.Message {
	// Find or create the 'gamer-sos' channel
	sosChannel, err := FindOrCreateTextChannelByName(s, guildID, "gamer-sos")
	if err != nil {
		fmt.Println("Error finding or creating gamer-sos channel:", err)
		return nil
	}

	interactableMessage := &discordgo.MessageSend{
		Content: message,
		Components: []discordgo.MessageComponent{
			discordgo.ActionsRow{
				Components: []discordgo.MessageComponent{
					discordgo.Button{
						Label:    "I'm in!",
						Style:    discordgo.SuccessButton,
						CustomID: "accept",
						Emoji: &discordgo.ComponentEmoji{
							Name: "🎮",
						},
					},
					discordgo.Button{
						Label:    "Can't make it",
						Style:    discordgo.DangerButton,
						CustomID: "reject",
						Emoji: &discordgo.ComponentEmoji{
							Name: "😿",
						},
					},
				},
			},
		},
	}

	return sendMessageToChannel(s, sosChannel.ID, interactableMessage)
}

func sendMessageToChannel(s *discordgo.Session, channelID string, richMessage *discordgo.MessageSend) *discordgo.Message {
	fmt.Printf("Sending \"%s\" to %s\n", richMessage.Content, channelID)

	chatMessage, err := s.ChannelMessageSendComplex(channelID, richMessage)
	if err != nil {
		fmt.Println("Error sending message:", err)
	}

	return chatMessage
}

func sendMessageToUser(s *discordgo.Session, userID string, message string) {
	channel, err := s.UserChannelCreate(userID)
	if err != nil {
		fmt.Println("Error creating DM channel,", err)
		return
	}
	fmt.Println("Sending message to user ", userID)
	fmt.Println("Channel ID ", channel.ID)
	_, err = s.ChannelMessageSend(channel.ID, message)
	if err != nil {
		fmt.Println("Error sending message,", err)
		return
	}
}
