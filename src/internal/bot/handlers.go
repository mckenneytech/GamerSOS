package bot

import (
	"fmt"
	"os"
	"strings"

	"github.com/bwmarrin/discordgo"
)

func VoiceStateUpdate(s *discordgo.Session, v *discordgo.VoiceStateUpdate) {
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
		}

		if channel.Name == "Just Chilling" && channel.Type == discordgo.ChannelTypeGuildVoice {
			justChillingVoiceChannelID = channel.ID
		}

	}

	if v.ChannelID == gamerSOSVoiceChannelID {
		// Find the role
		role, err := FindRoleByName(s, v.GuildID, "Gamer SOS")
		if err != nil {
			fmt.Println("error finding role,", err)
			return
		}

		// Ping the gamer-sos channel
		sendMessageToGamerSOS(s, v.GuildID, fmt.Sprintf("<@&%s> <@%s> joined the Gamer SOS voice channel!", role.ID, v.UserID))
	}

	if v.ChannelID == justChillingVoiceChannelID {
		// send a direct message to a specified user
		userId := os.Getenv("USER_ID_TO_NOTIFY")
		user, err := s.User(userId)
		if err != nil {
			fmt.Println("error finding user,", err)
			return
		}

		if v.UserID == userId {
			return
		}

		sendMessageToUser(s, user.ID, fmt.Sprintf("<@%s> joined the Just Chilling voice channel!", v.UserID))
	}
}

// Send a message to the gamer-sos channel when a message is sent with the alert code
func MessageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == BotID {
		return
	}

	if strings.ToLower(m.Content) == "gamer sos" || strings.ToLower(m.Content) == "!g" {
		role, err := FindRoleByName(s, m.GuildID, "Gamer SOS")
		if err != nil {
			fmt.Println("error finding role,", err)
			return
		}

		// Ping the gamer-sos channel
		sendMessageToGamerSOS(s, m.GuildID, fmt.Sprintf("Attention <@&%s> %s called a Gamer SOS!", role.ID, m.Author.Mention()))
	}
}
