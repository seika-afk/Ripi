package bot

import (
	"fmt"
	"go_bot/config"
	"github.com/bwmarrin/discordgo"
	"strings"
"strconv"
)

var BotID string
var goBot *discordgo.Session

func Start() {
	fmt.Println("Starting bot...")

	var err error
	goBot, err = discordgo.New("Bot " + config.Token)
	if err != nil {
		fmt.Println("Error creating session:", err)
		return
	}
	fmt.Println("Session created")

	goBot.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent

	u, err := goBot.User("@me")
	if err != nil {
		fmt.Println("Error getting bot user:", err)
		return
	}
	BotID = u.ID
	fmt.Println("Bot ID:", BotID)

	goBot.AddHandler(messageHandler)

	err = goBot.Open()
	if err != nil {
		fmt.Println("Error opening connection:", err)
		return
	}
	fmt.Println("Connection opened")
	fmt.Println("Bot is Running")
}

func messageHandler(s *discordgo.Session, m *discordgo.MessageCreate) {

	//fmt.Println("Message received:", m.Content)

	if m.Author == nil {
		fmt.Println("Author is nil")
		return
	}

//	fmt.Println("Author ID:", m.Author.ID)

	if m.Author.ID == BotID {
		fmt.Println("Ignored own message")
		return
	}

if strings.HasPrefix(m.Content, "say ") {

    content := strings.TrimPrefix(m.Content, "say ")

    parts := strings.Split(content, ":")

    if len(parts) != 2 {
        s.ChannelMessageSend(m.ChannelID, "Invalid format. Use: say message:number")
        return
    }

    msg := strings.TrimSpace(parts[0])
    countStr := strings.TrimSpace(parts[1])

    count, err := strconv.Atoi(countStr)
    if err != nil {
        s.ChannelMessageSend(m.ChannelID, "Invalid number")
        return
    }

    for i := 0; i < count; i++ {
        _, err := s.ChannelMessageSend(m.ChannelID, msg)
        if err != nil {
            fmt.Println("Send error:", err)
            return
        }
    }
}

}
