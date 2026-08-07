package service_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/LifeforDream/pract-gophermart/internal/service"
)

func TestValidateLuhn(t *testing.T) {
	tests := []struct {
		name   string
		number string
		want   bool
	}{
		{"valid from spec example", "12345678903", true},
		{"valid another", "9278923470", true},
		{"invalid checksum", "12345678901", false},
		{"empty string", "", false},
		{"non-digit characters", "1234abcd", false},
		{"single valid digit", "0", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, service.ValidateLuhn(tt.number))
		})
	}
}
