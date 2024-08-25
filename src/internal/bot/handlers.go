package bot

import (
	"fmt"
	"os"
	"strings"

	"github.com/bwmarrin/discordgo"
)

var respondedUsers map[string]bool
var currentSOSMessageID *discordgo.Message

func VoiceStateUpdate(s *discordgo.Session, v *discordgo.VoiceStateUpdate) {
	fmt.Print("Received voice state update")

	// Fetch all channels in the guild
	if v.BeforeUpdate != nil && v.BeforeUpdate.ChannelID == v.ChannelID {
		fmt.Println("User moved to the same channel, skipping")
		return
	}

	gamerSOSVoiceChannel, err := FindOrCreateVoiceChannelByName(s, v.GuildID, "Gamer SOS")
	if err != nil {
		fmt.Println("error finding gamer SOS channel,", err)
		return
	}
	justChillingVoiceChannel, err := FindOrCreateVoiceChannelByName(s, v.GuildID, "Just Chilling")
	if err != nil {
		fmt.Println("error finding Just Chilling channel,", err)
		return
	}

	if v.ChannelID == gamerSOSVoiceChannel.ID {
		handleGamerSOSVoiceChannelUpdate(s, v)
	}

	if v.ChannelID == justChillingVoiceChannel.ID {
		handleJustChillingVoiceChannelUpdate(s, v, justChillingVoiceChannel)
	}
}

// Check if the message is a Gamer SOS call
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
		sendUpTheFlare(s, m.GuildID, fmt.Sprintf("Attention <@&%s> %s called a Gamer SOS!", role.ID, m.Author.Mention()))
	}
}

func InteractionCreate(s *discordgo.Session, i *discordgo.InteractionCreate) {
	fmt.Println("Received interaction ", i.Type)

	if respondedUsers == nil {
		respondedUsers = make(map[string]bool)
	}
	if currentSOSMessageID == nil {
		currentSOSMessageID = &discordgo.Message{}
	}
	if currentSOSMessageID.ID != i.Message.ID {
		fmt.Println("Ignoring interaction for old message")
		err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseDeferredMessageUpdate,
		})
		if err != nil {
			fmt.Println("Error responding to interaction:", err)
		}
		return
	}

	if i.Type == discordgo.InteractionMessageComponent {
		fmt.Println("Received message component interaction")
		// Handle button clicks
		data := i.MessageComponentData()
		userID := i.Member.User.ID
		var response string
		fmt.Println("Data: ", data)

		switch data.CustomID {
		case "accept":
			respondedUsers[userID] = true
		case "reject":
			respondedUsers[userID] = false
		}

		// Update the message with the user's response
		content := updateMessageContent(i.Message.Content + "\n" + fmt.Sprintf("<@%s> %s", userID, response))

		// Acknowledge the interaction
		err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseUpdateMessage,
			Data: &discordgo.InteractionResponseData{
				Content:    content,
				Components: i.Message.Components,
			},
		})
		if err != nil {
			fmt.Println("Error responding to interaction:", err)
		}
	}
}

func sendUpTheFlare(s *discordgo.Session, guildID string, message string) {
	fmt.Println("Starting a new SOS call")

	respondedUsers = make(map[string]bool)

	role, err := FindRoleByName(s, guildID, "Gamer SOS")
	if err != nil {
		fmt.Println("error finding role,", err)
		return
	}

	// Ping the gamer-sos channel
	fmt.Println("Sending message to gamer-sos")
	currentSOSMessageID = sendMessageToGamerSOS(s, guildID, fmt.Sprintf("Attention <@&%s> %s", role.ID, message))
}

func updateMessageContent(originalContent string) string {
	// Split the original content to separate the SOS call from responses
	parts := strings.SplitN(originalContent, "\n", 2)
	sosCall := parts[0]

	// Generate the updated response summary
	var joining, cantMakeIt []string
	for userID, accepted := range respondedUsers {
		if accepted {
			joining = append(joining, fmt.Sprintf("<@%s>", userID))
		} else {
			cantMakeIt = append(cantMakeIt, fmt.Sprintf("<@%s>", userID))
		}
	}

	var joiningReponses, cantMakeItResponses string
	if len(joining) != 0 {
		joiningReponses = fmt.Sprintf("Joining: %s\n", strings.Join(joining, ", "))
	}

	if len(cantMakeIt) != 0 {
		cantMakeItResponses = fmt.Sprintf("Can't make it: %s\n", strings.Join(cantMakeIt, ", "))
	}

	responses := fmt.Sprintf("%s%s", joiningReponses, cantMakeItResponses)

	// Combine the original SOS call with the updated responses
	return fmt.Sprintf("%s\n\n%s", sosCall, responses)
}

func handleGamerSOSVoiceChannelUpdate(s *discordgo.Session, v *discordgo.VoiceStateUpdate) {
	fmt.Println("Someone joined the Gamer SOS voice channel")

	role, err := FindRoleByName(s, v.GuildID, "Gamer SOS")
	if err != nil {
		fmt.Println("error finding role,", err)
		return
	}

	fmt.Println("Sending message to gamer-sos")
	sendUpTheFlare(s, v.GuildID, fmt.Sprintf("<@&%s> <@%s> joined the Gamer SOS voice channel!", role.ID, v.UserID))
}

func handleJustChillingVoiceChannelUpdate(s *discordgo.Session, v *discordgo.VoiceStateUpdate, justChillingVoiceChannel *discordgo.Channel) {
	fmt.Println("Someone joined the Just Chilling voice channel")
	userId := os.Getenv("USER_ID_TO_NOTIFY")
	user, err := s.User(userId)
	if err != nil {
		fmt.Println("error finding user,", err)
		return
	}

	if v.UserID == userId {
		fmt.Println(userId + " joined the Just Chilling voice channel, skipping")
		return
	}

	var members = justChillingVoiceChannel.Members
	fmt.Println("Members in the Just Chilling voice channel", members)
	for _, member := range members {
		fmt.Println("Checking member ID", member.UserID)
		if member.UserID == userId {
			fmt.Println(userId + " is already in the Just Chilling voice channel")
			return
		}
	}

	fmt.Println("Sending message to " + userId)
	sendMessageToUser(s, user.ID, fmt.Sprintf("<@%s> joined the Just Chilling voice channel!", v.UserID))
}
