package domain

type UploadedFile struct {
	FileName     string `json:"filename"`
	OriginalName string `json:"original_name"`
	Path         string `json:"path"`
	Size         int64  `json:"size"`
	ContentType  string `json:"content_type"`
}

// PageQuery configures backend pagination and optional bypass for dropdown/export callers.
type PageQuery struct {
	Page    int
	PerPage int
	All     bool
}