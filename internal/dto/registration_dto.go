package dto

type CreateRegistrationRequest struct {
	CompetitionID string `json:"competition_id" binding:"required"`

	Institution string `json:"institution" binding:"required"`

	PhoneNumber string `json:"phone_number" binding:"required"`

	PaymentProof string `json:"payment_proof"`
}
