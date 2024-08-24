package main

import (
	"fmt"
	"gamersos/src/internal/bot"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Starting bot...")
	go trickHeroku()

	dg := bot.SetupBot(getToken())
	dg.AddHandler(bot.MessageCreate)
	dg.AddHandler(bot.VoiceStateUpdate)
	dg.AddHandler(bot.InteractionCreate)

	err := dg.Open()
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
