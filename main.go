package main

import (
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	// Токен бота
	botToken := "8738227368:AAHmCff9sj_I-jUElB-NpA8nVG_hwYuW4OI"

	// Инициализируем бота
	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		log.Panic(err)
	}

	bot.Debug = false
	log.Printf("Авторизован как аккаунт %s", bot.Self.UserName)

	// Устанавливаем канал обновлений
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	// Ссылки
	channelURL := "https://t.me/slivitiktok121"                                        // Ссылка на Telegram канал
	siteURL := "https://clck.ru/3V6nW7"                                                // Ссылка на сайт
	photoURL := "https://1s4oyld5dc.ucarecd.net/8db50816-c930-45e2-bb86-91ba6eafd869/" // Ссылка на фото

	// Обрабатываем обновления
	for update := range updates {
		if update.Message == nil {
			continue
		}

		// Команда /start или любое текстовое сообщение
		if update.Message.IsCommand() && update.Message.Command() == "start" || update.Message.Text != "" {
			welcomeText := "Приветствую! 👋\n\n" +
				"Вот ссылка на переходник: " + channelURL + "\n" +
				"И ссылка на сайт: " + siteURL + "\n\n" +
				"В данном канале собрано более 100+ паков горячих видео и фото популярных тиктокерш и стримерш в одном канале 🔥\n\n" +
				"Приятного просмотра! ✨"

			// Сначала отправляем фото по URL
			photo := tgbotapi.NewPhoto(update.Message.Chat.ID, tgbotapi.FileURL(photoURL))
			photo.Caption = welcomeText
			photo.ParseMode = "Markdown"

			if _, err := bot.Send(photo); err != nil {
				log.Printf("Ошибка отправки фото: %v", err)
				// Если фото не отправилось, отправляем только текст
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, welcomeText)
				msg.ParseMode = "Markdown"
				if _, err := bot.Send(msg); err != nil {
					log.Printf("Ошибка отправки сообщения: %v", err)
				}
			}
		}
	}
}
