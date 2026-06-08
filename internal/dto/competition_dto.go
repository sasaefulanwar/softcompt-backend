package dto

import "time"

type CreateCompetitionRequest struct {
	Title             string    `json:"title" binding:"required"`
	Description       string    `json:"description"`
	RegistrationStart time.Time `json:"registration_start" binding:"required"`
	RegistrationEnd   time.Time `json:"registration_end" binding:"required"`
	SubmissionStart   time.Time `json:"submission_start" binding:"required"`
	SubmissionEnd     time.Time `json:"submission_end" binding:"required"`
	AnnouncementDate  time.Time `json:"announcement_date" binding:"required"`
	Status            string    `json:"status"`
}

type UpdateCompetitionRequest struct {
	Title             string    `json:"title"`
	Description       string    `json:"description"`
	RegistrationStart time.Time `json:"registration_start"`
	RegistrationEnd   time.Time `json:"registration_end"`
	SubmissionStart   time.Time `json:"submission_start"`
	SubmissionEnd     time.Time `json:"submission_end"`
	AnnouncementDate  time.Time `json:"announcement_date"`
	Status            string    `json:"status"`
}
