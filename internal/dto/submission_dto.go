package dto

type CreateSubmissionRequest struct {
	RegistrationID string `json:"registration_id" binding:"required"`

	GithubURL string `json:"github_url"`

	DemoURL string `json:"demo_url"`

	FigmaURL string `json:"figma_url"`

	FileURL string `json:"file_url"`
}
