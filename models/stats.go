package models

type UserStats struct {
	AcceptedRequests int `json:"accepted_requests"`
	RejectedRequests int `json:"rejected_requests"`
}