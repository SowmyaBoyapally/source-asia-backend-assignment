package handlers

import (
	"backend-assignment/models"
	"backend-assignment/services"
	"backend-assignment/storage"
	"net/http"

	"github.com/gin-gonic/gin"
)

func HandleRequest(c *gin.Context) {

	var req models.RequestBody

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid JSON",
		})

		return
	}

	if req.UserID == "" {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "user_id is required",
		})

		return
	}

	if req.Payload == nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "payload is required",
		})

		return
	}

	allowed := services.AllowRequest(req.UserID)

	if !allowed {

		c.JSON(http.StatusTooManyRequests, gin.H{
			"error": "rate limit exceeded",
		})

		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "request accepted",
	})
}

func GetStats(c *gin.Context) {

	c.JSON(http.StatusOK, storage.Stats)
}