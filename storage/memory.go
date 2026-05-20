package storage

import (
	"backend-assignment/models"
	"sync"
	"time"
)

var RateLimiterMutex sync.Mutex

var UserRequests = make(map[string][]time.Time)

var Stats = make(map[string]*models.UserStats)

var ProductMutex sync.RWMutex

var Products = make(map[string]*models.Product)

var SKUIndex = make(map[string]string)