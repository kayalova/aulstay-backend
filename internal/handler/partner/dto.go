package partner

type CreatePartnerRequest struct {
	Name  string  `json:"name"`
	Phone string  `json:"phone"`
	Email *string `json:"email"`
}

type Partner struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Email     *string `json:"email"`
	Phone     string  `json:"phone"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"created_at"`
}
