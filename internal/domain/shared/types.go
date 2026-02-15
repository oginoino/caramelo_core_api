package shared

import (
	"errors"
	"regexp"
)

// DocumentType defines the type of document (CPF, CNPJ, CNH, etc.)
type DocumentType string

const (
	DocumentTypeCPF  DocumentType = "CPF"
	DocumentTypeCNPJ DocumentType = "CNPJ"
	DocumentTypeCNH  DocumentType = "CNH"
	DocumentTypeRG   DocumentType = "RG"
)

// Document represents an identification document.
type Document struct {
	Type  DocumentType `json:"type"`
	Value string       `json:"value"`
}

// Validate checks if the document is valid based on its type.
// TODO: Implement actual algorithm validation (mod 11 for CPF/CNPJ).
func (d Document) Validate() error {
	if d.Value == "" {
		return errors.New("document value is required")
	}
	// Simplified validation for example purposes
	switch d.Type {
	case DocumentTypeCPF:
		if len(d.Value) != 11 {
			return errors.New("invalid CPF length")
		}
	case DocumentTypeCNPJ:
		if len(d.Value) != 14 {
			return errors.New("invalid CNPJ length")
		}
	case DocumentTypeCNH:
		if len(d.Value) == 0 {
			return errors.New("invalid CNH")
		}
	}
	return nil
}

// Address represents a physical address.
type Address struct {
	Street     string `json:"street"`
	Number     string `json:"number"`
	Complement string `json:"complement,omitempty"`
	Neighborhood string `json:"neighborhood"`
	City       string `json:"city"`
	State      string `json:"state"`
	ZipCode    string `json:"zip_code"`
	Country    string `json:"country"`
}

// Email represents an email address.
type Email string

func (e Email) Validate() error {
	// Simple regex for email validation
	regex := `^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,4}$`
	matched, _ := regexp.MatchString(regex, string(e))
	if !matched {
		return errors.New("invalid email format")
	}
	return nil
}

// Phone represents a contact phone number.
type Phone struct {
	CountryCode string `json:"country_code"` // e.g. "55"
	AreaCode    string `json:"area_code"`    // e.g. "11"
	Number      string `json:"number"`       // e.g. "999999999"
}

func (p Phone) String() string {
	return "+" + p.CountryCode + p.AreaCode + p.Number
}
