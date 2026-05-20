package services

import (
	"backend-assignment/models"
	"backend-assignment/storage"
	"time"
)

const MaxRequests = 5

func AllowRequest(userID string) bool {

	storage.RateLimiterMutex.Lock()
	defer storage.RateLimiterMutex.Unlock()

	now := time.Now()

	requests := storage.UserRequests[userID]

	var validRequests []time.Time

	for _, t := range requests {

		if now.Sub(t) < time.Minute {
			validRequests = append(validRequests, t)
		}
	}

	if len(validRequests) >= MaxRequests {

		if storage.Stats[userID] == nil {
			storage.Stats[userID] = &models.UserStats{}
		}

		storage.Stats[userID].RejectedRequests++

		storage.UserRequests[userID] = validRequests

		return false
	}

	validRequests = append(validRequests, now)

	storage.UserRequests[userID] = validRequests

	if storage.Stats[userID] == nil {
		storage.Stats[userID] = &models.UserStats{}
	}

	storage.Stats[userID].AcceptedRequests++

	return true
}