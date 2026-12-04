package pricing

import (
	"errors"
	"time"
)

const (
	AudienceIndividual = "individual"
	AudienceOrg        = "org"
)

var (
	ErrNotFound = errors.New("pricing: not found")
	ErrInvalid  = errors.New("pricing: invalid input")
)

type Tier struct {
	ID          string
	Audience    string
	Position    int16
	Name        string
	Price       string
	BillingNote string
	Tagline     string
	Features    []string
	CTALabel    string
	CTADisabled bool
	CTAHref     *string
	Highlighted bool
	UpdatedBy   *string
	UpdatedAt   time.Time
}
