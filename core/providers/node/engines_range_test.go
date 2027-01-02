package node

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsMinimumMetBy(t *testing.T) {
	tests := []struct {
		nodeRange string
		want      bool
	}{
		{">=8.9", true},
		{">= 18", true},
		{"^20.19.0 || >=22.12.0", true},
		{">=18 <23", false},
		{">=26", false},
		{"^22.0.0", false},
		{"24", false},
		{"*", false},
		{"lts/*", false},
	}

	for _, tt := range tests {
		t.Run(tt.nodeRange, func(t *testing.T) {
			require.Equal(t, tt.want, isMinimumMetBy(tt.nodeRange, "24.24.0"))
		})
	}
}
