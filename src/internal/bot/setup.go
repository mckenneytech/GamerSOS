package bot

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
)

var (
	Token string
	BotID string
)

func SetupBot(token string) *discordgo.Session {
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		fmt.Println("error creating Discord session,", err)

		return nil
	}

	dg.Identify.Intents = dg.Identify.Intents | discordgo.IntentsGuildMembers | discordgo.IntentsGuildMessages

	u, err := dg.User("@me")
	if err != nil {
		fmt.Println("error obtaining account details,", err)
		return nil
	}

	BotID = u.ID

	return dg
}
