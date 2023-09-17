package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

var (
	Token string
	BotID string
)

func init() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	Token = os.Getenv("BOT_TOKEN")
}

func main() {
	go trickHeroku()

	dg, err := discordgo.New("Bot " + Token)
	if err != nil {
		fmt.Println("error creating Discord session,", err)
		return
	}

	dg.Identify.Intents = dg.Identify.Intents | discordgo.IntentsGuildMembers | discordgo.IntentsGuildMessages

	u, err := dg.User("@me")
	if err != nil {
		fmt.Println("error obtaining account details,", err)
		return
	}

	BotID = u.ID

	dg.AddHandler(messageCreate)
	dg.AddHandler(voiceStateUpdate)

	err = dg.Open()
	if err != nil {
		fmt.Println("error opening connection,", err)
		return
	}

	fmt.Println("Bot is now running. Press CTRL-C to exit.")
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt, os.Kill)
	<-sc

	_ = dg.Close()
}

// Send a message to the gamer-sos channel when a message is sent with the alert code
func messageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == BotID {
		return
	}

	if strings.ToLower(m.Content) == "gamer sos" || strings.ToLower(m.Content) == "!g" {
		role, err := findRoleByName(s, m.GuildID, "Gamer SOS")
		if err != nil {
			fmt.Println("error finding role,", err)
			return
		}

		// Ping the gamer-sos channel
		sendMessageToGamerSOS(s, m.GuildID, fmt.Sprintf("Attention <@&%s> %s called a Gamer SOS!", role.ID, m.Author.Mention()))
	}
}

func voiceStateUpdate(s *discordgo.Session, v *discordgo.VoiceStateUpdate) {
	// Fetch all channels in the guild
	channels, _ := s.GuildChannels(v.GuildID)
	var gamerSOSVoiceChannelID string

	// Iterate over the channels to find the Gamer SOS voice channel
	for _, channel := range channels {
		if channel.Name == "Gamer SOS" && channel.Type == discordgo.ChannelTypeGuildVoice {
			gamerSOSVoiceChannelID = channel.ID
			break
		}
	}

	if v.ChannelID == gamerSOSVoiceChannelID {
		// Find the role
		role, err := findRoleByName(s, v.GuildID, "Gamer SOS")
		if err != nil {
			fmt.Println("error finding role,", err)
			return
		}

		// Ping the gamer-sos channel
		sendMessageToGamerSOS(s, v.GuildID, fmt.Sprintf("<@&%s> <@%s> joined the Gamer SOS voice channel!", role.ID, v.UserID))
	}
}

func findRoleByName(s *discordgo.Session, guildID string, name string) (*discordgo.Role, error) {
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

func trickHeroku() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("Hello World!"))
	})

	http.ListenAndServe(":"+os.Getenv("PORT"), nil)
}
