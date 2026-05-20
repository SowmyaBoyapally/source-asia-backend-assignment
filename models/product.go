package models

type Product struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	SKU        string   `json:"sku"`
	ImageURLs  []string `json:"image_urls"`
	VideoURLs  []string `json:"video_urls"`
}