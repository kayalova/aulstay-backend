package client

import (
	"aulstay/internal/domain"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type TelegramClient struct {
	token  string
	chatID string
	http   *http.Client // todo: хранить ли в структуре или использовать http.DefaultClient
}

func NewTelegramClient(token, chatID string) *TelegramClient {
	return &TelegramClient{
		token:  token,
		chatID: chatID,
		http:   &http.Client{}, // todo: подумать нужен ли нам тут таймаут
	}
}

func (t *TelegramClient) NewBooking(ctx context.Context, booking domain.Booking, home domain.Home) error {
	text := fmt.Sprintf(
		"🏠 Новое бронирование!\n\n"+
			"Хозяин: %s, %s\n"+
			"Домик: %s (%s, %s)\n"+
			"Гость: %s\n"+
			"Телефон: %s\n"+
			"Email: %s\n"+
			"Даты: %s — %s\n"+
			"Гостей: %d\n"+
			"Сумма: %.0f ₽\n"+
			"Комментарий: %s",
		home.HostName, home.HostPhone,
		home.Title, home.District, home.Village,
		booking.GuestName,
		booking.GuestPhone,
		booking.GuestEmail,
		booking.CheckIn.Format("02.01.2006"),
		booking.CheckOut.Format("02.01.2006"),
		booking.GuestCount,
		booking.TotalPrice,
		commentOrDash(booking.Comment),
	)
	return t.send(ctx, text)
}

func commentOrDash(c *string) string {
	if c == nil || *c == "" {
		return "—"
	}
	return *c
}

func (t *TelegramClient) NewPartnerRequest(ctx context.Context, partner domain.Partner) error {
	email := "не указан"

	if partner.Email != nil {
		email = *partner.Email
	}
	text := fmt.Sprintf(
		"🤝 Запрос на партнерство!\n\n"+
			"ФИО: %s\n"+
			"Телефон: %s\n"+
			"Email: %s\n"+
			"ID в базе данных: %s",
		partner.Name,
		partner.Phone,
		email,
		partner.ID,
	)

	return t.send(ctx, text)
}

func (t *TelegramClient) send(ctx context.Context, text string) error {
	body, _ := json.Marshal(map[string]string{
		"chat_id": t.chatID,
		"text":    text,
	})

	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", t.token)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil { // логировать выше - в месте вызова
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := t.http.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("telegram api error: status %d, body: %s", resp.StatusCode, body)
	}

	return nil
}

func (t *TelegramClient) Alert(ctx context.Context, msg string) {
	ctx, cancel := context.WithTimeout(ctx, time.Second*15)
	defer cancel()
	if err := t.send(ctx, "🚨 ERROR: "+msg); err != nil {
		log.Println("alert send failed:", err)
	}
}
