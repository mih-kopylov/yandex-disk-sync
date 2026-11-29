package disk

import "time"

// Resource reflects a Yandex Disk resource returned by GET /v1/disk/resources.
type Resource struct {
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	Path     string    `json:"path"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
	Embedded *Embedded `json:"_embedded,omitempty"`
}

// Embedded holds the paginated list of children of a folder resource.
type Embedded struct {
	Items  []*Resource `json:"items"`
	Total  int         `json:"total"`
	Limit  int         `json:"limit"`
	Offset int         `json:"offset"`
}
