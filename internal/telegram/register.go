package telegram

func (b *Bot) RegisterHandlers(
	adminTelegramID int64,
) {
	b.StartHandler(adminTelegramID)
}
