package bot

import (
	"fmt"
	"os"
	"strings"

	"github.com/bwmarrin/discordgo"
)

func VoiceStateUpdate(s *discordgo.Session, v *discordgo.VoiceStateUpdate) {
	fmt.Print("Received voice state update")

	// Fetch all channels in the guild
	if v.BeforeUpdate != nil && v.BeforeUpdate.ChannelID == v.ChannelID {
		fmt.Println(v.BeforeUpdate.ChannelID == v.ChannelID)
		return
	}
	channels, _ := s.GuildChannels(v.GuildID)
	var gamerSOSVoiceChannelID string
	var justChillingVoiceChannelID string

	// Iterate over the channels to find the Gamer SOS voice channel
	for _, channel := range channels {
		if channel.Name == "Gamer SOS" && channel.Type == discordgo.ChannelTypeGuildVoice {
			gamerSOSVoiceChannelID = channel.ID
			fmt.Println("Gamer SOS voice channel ID", gamerSOSVoiceChannelID)
		}

		if channel.Name == "Just Chilling" && channel.Type == discordgo.ChannelTypeGuildVoice {
			justChillingVoiceChannelID = channel.ID
			fmt.Println("Just Chilling voice channel ID", justChillingVoiceChannelID)
		}

	}

	if v.ChannelID == gamerSOSVoiceChannelID {
		fmt.Println("Someone joined the Gamer SOS voice channel")
		// Find the role
		role, err := FindRoleByName(s, v.GuildID, "Gamer SOS")
		if err != nil {
			fmt.Println("error finding role,", err)
			return
		}

		// Ping the gamer-sos channel
		fmt.Println("Sending message to gamer-sos")
		sendMessageToGamerSOS(s, v.GuildID, fmt.Sprintf("<@&%s> <@%s> joined the Gamer SOS voice channel!", role.ID, v.UserID))
	}

	if v.ChannelID == justChillingVoiceChannelID {
		fmt.Println("Someone joined the Just Chilling voice channel")
		userId := os.Getenv("USER_ID_TO_NOTIFY")
		user, err := s.User(userId)
		if err != nil {
			fmt.Println("error finding user,", err)
			return
		}

		if v.UserID == userId {
			fmt.Println(userId + " joined the Just Chilling voice channel")
			return
		}

		// Send a message to the user
		fmt.Println("Sending message to user")
		sendMessageToUser(s, user.ID, fmt.Sprintf("<@%s> joined the Just Chilling voice channel!", v.UserID))
	}
}

// Send a message to the gamer-sos channel when a message is sent with the alert code
func MessageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == BotID {
		return
	}

	if strings.ToLower(m.Content) == "gamer sos" || strings.ToLower(m.Content) == "!g" {
		fmt.Println("Gamer SOS message received")
		role, err := FindRoleByName(s, m.GuildID, "Gamer SOS")
		if err != nil {
			fmt.Println("error finding role,", err)
			return
		}

		// Ping the gamer-sos channel
		fmt.Println("Sending message to gamer-sos")
		sendMessageToGamerSOS(s, m.GuildID, fmt.Sprintf("Attention <@&%s> %s called a Gamer SOS!", role.ID, m.Author.Mention()))
	}
}

func InteractionCreate(s *discordgo.Session, i *discordgo.InteractionCreate) {
	fmt.Println("Received interaction")
	fmt.Println(i.Type)
	if i.Type == discordgo.InteractionMessageComponent {
		fmt.Println("Received message component interaction")
		// Handle button clicks
		data := i.MessageComponentData()
		userID := i.Member.User.ID
		var response string
		fmt.Println("Data: ", data)

		switch data.CustomID {
		case "accept":
			response = "is joining the game!"
		case "reject":
			response = "can't make it."
		}

		// Update the message with the user's response
		content := i.Message.Content + fmt.Sprintf("\n<@%s> %s", userID, response)
		_, err := s.ChannelMessageEdit(i.ChannelID, i.Message.ID, content)
		if err != nil {
			fmt.Println("Error editing message:", err)
		}

		// Acknowledge the interaction
		err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseUpdateMessage,
			Data: &discordgo.InteractionResponseData{
				Content: content,
			},
		})
		if err != nil {
			fmt.Println("Error responding to interaction:", err)
		}
	}
}
