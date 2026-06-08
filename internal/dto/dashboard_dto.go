package dto

type DashboardResponse struct {
	TotalCompetitions     int64 `json:"total_competitions"`
	TotalRegistrations    int64 `json:"total_registrations"`
	ApprovedRegistrations int64 `json:"approved_registrations"`
	PendingRegistrations  int64 `json:"pending_registrations"`
	TotalSubmissions      int64 `json:"total_submissions"`
}
