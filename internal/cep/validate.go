package cep

import (
	"strings"
	"unicode"
)

// NormalizeDigits remove não-dígitos e retorna apenas os dígitos contidos na string.
func NormalizeDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ValidateRaw aceita apenas dígitos e hífen; exige exatamente 8 dígitos após normalização.
func ValidateRaw(raw string) (digits string, err error) {
	if raw == "" {
		return "", ErrInvalidZipcode
	}
	for _, r := range raw {
		if unicode.IsDigit(r) || r == '-' {
			continue
		}
		return "", ErrInvalidZipcode
	}
	digits = NormalizeDigits(raw)
	if len(digits) != 8 {
		return "", ErrInvalidZipcode
	}
	return digits, nil
}

// ValidateNormalized exige exatamente 8 dígitos (já normalizados).
func ValidateNormalized(digits string) error {
	if len(digits) != 8 {
		return ErrInvalidZipcode
	}
	return nil
}
