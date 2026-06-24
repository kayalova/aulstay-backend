package client

import (
	"aulstay/internal/domain"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type EmailClient struct {
	apiKey string
	from   string
	http   *http.Client
}

func NewEmailClient(apiKey, from string) *EmailClient {
	return &EmailClient{
		apiKey: apiKey,
		from:   from,
		http:   &http.Client{},
	}
}

func (c *EmailClient) BookingConfirmed(ctx context.Context, booking domain.Booking, home domain.Home) error {
	subject := "Ваше бронирование подтверждено"
	body := fmt.Sprintf(
		"Здравствуйте, %s!\n\n"+
			"Спасибо, что выбрали Aulstay. Ваше бронирование подтверждено — домик ждёт вас.\n\n"+
			"Домик: %s (%s, %s)\n"+
			"Заезд: %s\n"+
			"Выезд: %s\n"+
			"Гостей: %d\n"+
			"Сумма: %.0f ₽\n\n"+
			"Мы свяжемся с вами в ближайшее время, чтобы обсудить детали оплаты и ответить на вопросы.\n\n"+
			"Хорошей поездки и тёплого приёма в горах!\n\n"+
			"Это письмо отправлено автоматически, отвечать на него не нужно.\n\n"+
			"С уважением,\nКоманда Aulstay",
		booking.GuestName,
		home.Title, home.District, home.Village,
		booking.CheckIn.Format("02.01.2006"),
		booking.CheckOut.Format("02.01.2006"),
		booking.GuestCount,
		booking.TotalPrice,
	)

	return c.send(ctx, booking.GuestEmail, subject, body)
}

func (c *EmailClient) send(ctx context.Context, to, subject, text string) error {
	payload, _ := json.Marshal(map[string]any{
		"from":    c.from,
		"to":      []string{to},
		"subject": subject,
		"text":    text,
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://api.resend.com/emails", bytes.NewReader(payload))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("resend api error: status %d, body: %s", resp.StatusCode, body)
	}

	return nil
}
