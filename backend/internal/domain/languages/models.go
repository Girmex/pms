package languages

import "time"

type Language struct {
	ID           int               `json:"id"`
	Language     string            `json:"language"`
	ShortCode    string            `json:"short_code"`
	Active       int               `json:"active"`
	RTL          bool              `json:"rtl"`
	Status       int               `json:"status"`
	Translations map[string]string `json:"translations"`
	Created      time.Time         `json:"created"`
}