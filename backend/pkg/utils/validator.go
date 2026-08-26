package utils

import (
	"errors"
	"net/mail"
	"strings"
	"time"
)

func Required(fields ...string) error {
	for _, field := range fields {
		if strings.TrimSpace(field) == "" {
			return errors.New("required field is missing")
		}
	}
	return nil
}
func ValidEmail(value string) bool {
	address, err := mail.ParseAddress(value)
	return err == nil && address.Address == value
}
func ValidDOB(value string) bool { _, err := time.Parse("2006-01-02", value); return err == nil }

// Person1: email/DOB/required-field validation
