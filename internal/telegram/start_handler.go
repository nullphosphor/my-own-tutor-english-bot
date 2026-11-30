package telegram

import tele "gopkg.in/telebot.v4"

func (b *Bot) StartHandler(
	adminTelegramID int64,
) {
	b.Handle("/start", func(c tele.Context) error {
		user := c.Sender()

		if user.ID != adminTelegramID {
			return c.Send("You aren't an admin")
		}
		return c.Send("yw")
	})
}
