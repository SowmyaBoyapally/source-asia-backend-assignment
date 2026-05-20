package handlers

import (
	"backend-assignment/models"
	"backend-assignment/storage"
	"backend-assignment/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProductRequest struct {
	Name      string   `json:"name"`
	SKU       string   `json:"sku"`
	ImageURLs []string `json:"image_urls"`
	VideoURLs []string `json:"video_urls"`
}

func CreateProduct(c *gin.Context) {

	var req ProductRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid JSON",
		})

		return
	}

	if req.Name == "" || req.SKU == "" {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "name and sku are required",
		})

		return
	}

	if len(req.ImageURLs) > 20 || len(req.VideoURLs) > 20 {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "maximum 20 URLs allowed",
		})

		return
	}

	for _, url := range req.ImageURLs {

		if !utils.IsValidURL(url) {

			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid image URL",
			})

			return
		}
	}

	for _, url := range req.VideoURLs {

		if !utils.IsValidURL(url) {

			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid video URL",
			})

			return
		}
	}

	storage.ProductMutex.Lock()
	defer storage.ProductMutex.Unlock()

	if _, exists := storage.SKUIndex[req.SKU]; exists {

		c.JSON(http.StatusConflict, gin.H{
			"error": "duplicate sku",
		})

		return
	}

	id := uuid.New().String()

	product := &models.Product{
		ID:         id,
		Name:       req.Name,
		SKU:        req.SKU,
		ImageURLs:  req.ImageURLs,
		VideoURLs:  req.VideoURLs,
	}

	storage.Products[id] = product

	storage.SKUIndex[req.SKU] = id

	c.JSON(http.StatusCreated, product)
}

func ListProducts(c *gin.Context) {

	limitStr := c.DefaultQuery("limit", "20")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)

	if limit > 100 {
		limit = 100
	}

	type ProductListItem struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		SKU        string `json:"sku"`
		ImageCount int    `json:"image_count"`
		VideoCount int    `json:"video_count"`
	}

	storage.ProductMutex.RLock()
	defer storage.ProductMutex.RUnlock()

	var items []ProductListItem

	for _, product := range storage.Products {

		items = append(items, ProductListItem{
			ID:         product.ID,
			Name:       product.Name,
			SKU:        product.SKU,
			ImageCount: len(product.ImageURLs),
			VideoCount: len(product.VideoURLs),
		})
	}

	if offset >= len(items) {

		c.JSON(http.StatusOK, []ProductListItem{})

		return
	}

	end := offset + limit

	if end > len(items) {
		end = len(items)
	}

	c.JSON(http.StatusOK, items[offset:end])
}

func GetProduct(c *gin.Context) {

	id := c.Param("id")

	storage.ProductMutex.RLock()
	defer storage.ProductMutex.RUnlock()

	product, exists := storage.Products[id]

	if !exists {

		c.JSON(http.StatusNotFound, gin.H{
			"error": "product not found",
		})

		return
	}

	c.JSON(http.StatusOK, product)
}

type MediaRequest struct {
	ImageURLs []string `json:"image_urls"`
	VideoURLs []string `json:"video_urls"`
}

func AddMedia(c *gin.Context) {

	id := c.Param("id")

	var req MediaRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid JSON",
		})

		return
	}

	if len(req.ImageURLs) == 0 && len(req.VideoURLs) == 0 {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "at least one media URL required",
		})

		return
	}

	storage.ProductMutex.Lock()
	defer storage.ProductMutex.Unlock()

	product, exists := storage.Products[id]

	if !exists {

		c.JSON(http.StatusNotFound, gin.H{
			"error": "product not found",
		})

		return
	}

	product.ImageURLs = append(product.ImageURLs, req.ImageURLs...)
	product.VideoURLs = append(product.VideoURLs, req.VideoURLs...)

	c.JSON(http.StatusOK, product)
}