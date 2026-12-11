package stringsx

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClip(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		max      int
		expected string
	}{
		{"empty string", "", 5, ""},
		{"max zero", "hello", 0, ""},
		{"max negative", "hello", -3, ""},
		{"max equals length", "hello", 5, "hello"},
		{"max greater than length", "hi", 10, "hi"},
		{"max less than length", "hello world", 5, "hello"},
		{"unicode", "привет", 3, "при"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Clip(tt.input, tt.max)
			assert.Equal(t, tt.expected, got)
		})
	}
}