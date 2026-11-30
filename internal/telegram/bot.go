package telegram

import (
	"fmt"
	"log"
	"time"

	tele "gopkg.in/telebot.v4"
)

type Bot struct {
	*tele.Bot
}

func NewBot(token string) (*Bot, error) {
	pref := tele.Settings{
		Token:       token,
		Poller:      &tele.LongPoller{Timeout: 10 * time.Second},
		Synchronous: true,
	}

	bot, err := tele.NewBot(pref)
	if err != nil {
		log.Println(err)
		return nil, fmt.Errorf("tele new bot: %w", err)
	}

	return &Bot{bot}, nil
}
