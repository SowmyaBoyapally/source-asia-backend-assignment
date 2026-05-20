package utils

import "net/url"

func IsValidURL(urlStr string) bool {

	u, err := url.Parse(urlStr)

	if err != nil {
		return false
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}

	return true
}