package bot

import (
	"fmt"
	"os"
	"strings"

	"github.com/bwmarrin/discordgo"
)

var respondedUsers map[string]bool
var currentSOSMessageID *discordgo.Message
var commandHandlers = map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate){
	"gamer-sos": func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "Sending a gamer SOS...",
			},
		})
	},
}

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

		// Ping the gamer-sos channel
		fmt.Println("Sending message to gamer-sos")
		sendUpTheFlare(s, m.GuildID, fmt.Sprintf("%s called a Gamer SOS!", m.Author.Mention()))
	}
}

func InteractionCreate(s *discordgo.Session, i *discordgo.InteractionCreate) {
	fmt.Println("Received interaction ", i.Type)

	if i.Type == discordgo.InteractionApplicationCommand {
		if h, ok := commandHandlers[i.ApplicationCommandData().Name]; ok {
			h(s, i)
		}
		CommandCreate(s, i)
		return
	}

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

func CommandCreate(s *discordgo.Session, i *discordgo.InteractionCreate) {
	fmt.Println("Received command ", i.ApplicationCommandData().Name)

	switch i.ApplicationCommandData().Name {
	case "gamer-sos":
		fmt.Println("Gamer SOS command received")

		if i.ApplicationCommandData().Options[0].StringValue() == "now" || i.ApplicationCommandData().Options[0].StringValue() == "" {
			// Ping the gamer-sos channel
			fmt.Println("Sending message to gamer-sos")
			sendUpTheFlare(s, i.GuildID, fmt.Sprintf("%s called a Gamer SOS!", i.Member.Mention()))
			return
		}

		if i.ApplicationCommandData().Options[0].StringValue() == "tonight" {
			// Schedule the SOS for tonight
			fmt.Println("Scheduling SOS for tonight")
			sendUpTheFlare(s, i.GuildID, fmt.Sprintf("%s wants to game tonight!", i.Member.Mention()))
			return
		}

		if i.ApplicationCommandData().Options[0].StringValue() == "tomorrow" {
			// Schedule the SOS for tomorrow
			fmt.Println("Scheduling SOS for tomorrow")
			sendUpTheFlare(s, i.GuildID, fmt.Sprintf("%s wants to game tomorrow!", i.Member.Mention()))
			return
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
	currentSOSMessageID = sendMessageToGamerSOS(s, guildID, fmt.Sprintf("%s <@&%s>", message, role.ID))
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

	fmt.Println("Sending message to gamer-sos")
	sendUpTheFlare(s, v.GuildID, fmt.Sprintf("<@%s> joined the Gamer SOS voice channel!", v.UserID))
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
