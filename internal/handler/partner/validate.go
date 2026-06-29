package partner

import (
	"errors"
)

func validateCreatePartner(req CreatePartnerRequest) error {
	if req.Name == "" {
		return errors.New("Укажите ваше имя")
	}
	if req.Phone == "" {
		return errors.New("Укажите номер телефона для связи")
	}
	return nil
}
