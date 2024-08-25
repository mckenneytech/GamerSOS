package main

import (
	"fmt"
	"gamersos/src/internal/bot"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

var (
	commands = []*discordgo.ApplicationCommand{
		{
			Name:        "gamer-sos",
			Description: "Send a gamer SOS with the option to schedule now, tonight, or tomorrow",
			Type:        discordgo.ChatApplicationCommand,
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "schedule",
					Description: "Schedule the SOS for now or later",
					Required:    true,
					Choices: []*discordgo.ApplicationCommandOptionChoice{
						{
							Name:  "Now",
							Value: "now",
						},
						{
							Name:  "Tonight",
							Value: "tonight",
						},
						{
							Name:  "Tomorrow",
							Value: "tomorrow",
						},
					},
				},
			},
		},
	}

	commandHandlers = map[string]func(s *discordgo.Session, i *discordgo.InteractionCreate){
		"gamer-sos": func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "Hey there! Congratulations, you just executed your first slash command",
				},
			})
		},
	}
)

func main() {
	fmt.Println("Starting bot...")
	go trickHeroku()

	dg := bot.SetupBot(getToken())
	dg.AddHandler(bot.MessageCreate)
	dg.AddHandler(bot.VoiceStateUpdate)
	dg.AddHandler(bot.InteractionCreate)
	dg.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if h, ok := commandHandlers[i.ApplicationCommandData().Name]; ok {
			h(s, i)
		}
	})

	err := dg.Open()
	if err != nil {
		fmt.Println("error opening connection,", err)
		return
	}

	fmt.Println("Bot is now running. Press CTRL-C to exit.")

	for _, guild := range dg.State.Guilds {
		fmt.Println("Registering commands for guild", guild.ID)
		registerCommandsForGuild(dg.State.User.ID, guild.ID, dg)
		fmt.Println("Commands registered for guild", guild.ID)
	}

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt, syscall.SIGTERM)
	<-sc

	_ = dg.Close()
}

func registerCommandsForGuild(userID string, guildID string, dg *discordgo.Session) []*discordgo.ApplicationCommand {
	registeredCommands := make([]*discordgo.ApplicationCommand, len(commands))

	for _, command := range commands {
		_, err := dg.ApplicationCommandCreate(userID, guildID, command)
		if err != nil {
			fmt.Println("Error creating command:", err)
		}
	}

	return registeredCommands
}

func trickHeroku() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("Hello World!"))
	})

	http.ListenAndServe(":"+os.Getenv("PORT"), nil)
}

func getToken() string {
	if os.Getenv("ENV") == "production" {
		return os.Getenv("BOT_TOKEN")
	}

	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	token := os.Getenv("BOT_TOKEN")

	return token
}
