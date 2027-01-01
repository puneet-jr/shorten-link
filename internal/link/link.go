package link

import (
	"time"
)

const (
	DefaultListLimit = 20
	maxListLimit 	= 100
)

type Link struct {
	ID             int64  `json:"id"`
	Code           string `json:"string"`
	DestinationURL string `json:"string"`
	ExpiresAt      *time.Time // nil means the link never expires
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type CreateLinkParams  struct {
	DestinationURL	string
	CustomCode 			string
	ExpiresAt				*time.Time
}

//Selects links with an ID below BeforeID, newest first.
type LimitParams struct {
	Limit  int
	BeforeID  int64
}

// Page represents paginated result of links
type Page struct {
	Links []Links
	NextBeforeID int64
}
