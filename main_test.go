package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)


func TestGenerateRandomElements(t *testing.T) {

	size := 100
	result := generateRandomElements(size)

	require.Equal(t, size, len(result))

	for _, v := range result {
		require.GreaterOrEqual(t, v, 0)
		require.Less(t, v, 100)
	}
}


func TestMaximum(t *testing.T) {

	tests := []struct {
		name  string
		input []int
		want  int
	}{
		{
			name:  "empty slice",
			input: []int{},
			want:  0,
		},
		{
			name:  "one element",
			input: []int{5},
			want:  5,
		},
		{
			name:   "normal case",
			input:  []int{1, 6, 2},
			want:   6,
		},
		{
			name:   "max at end",
			input:  []int{1, 5, 9},
			want:   9,
		},
		{
			name:   "max at start",
			input:  []int{7, 2, 5},
			want:   7,
		},
		{
			name:   "all equal",
			input:  []int{3, 3, 3},
			want:   3,
	},
}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.input)

			require.Equal(t, tt.want, got)
		})
	}
}


func testMaxChunks(t *testing.T) {

	tests := []struct{
		name  string
		input []int
	}{
		{
			name:  "empty slice",
			input: []int{},
		},
		{
			name:  "one element",
			input: []int{5},
		},
		{
			name:   "small slice",
			input:  []int{1, 6, 2},
		},
		{
			name:   "normal case",
			input:  []int{1, 2, 3, 100, 4, 5, 6, 7, 8, 9},
		},
		{
			name:   "large random",
			input:  generateRandomElements(1000),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T){
			want := maximum(tt.input)
			got := maxChunks(tt.input)

			require.Equal(t, want, got)
		})
	}

}