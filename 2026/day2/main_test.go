package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDay2(t *testing.T) {
	type test struct {
		input    string
		reorder  bool
		expected int
	}
	tests := []test{
		{"obbvb", false, 16},
		{"roygbv", false, 11},
		{"vbgyor", false, 30},
		{"vvvvvv", false, 35},
		{"rybryb", true, 32},
		{"vrvbvg", true, 33},
		{"groovyyoyo", true, 55},
		{"roygbvroygbvroygbv", true, 103},
	}
	for _, o := range tests {
		t.Run(o.input+"_"+fmt.Sprint(o.reorder), func(t *testing.T) {
			got := day2(o.input, o.reorder)
			assert.Equal(t, o.expected, got)
		})
	}
}

func TestRearrange(t *testing.T) {
	type test struct {
		input    string
		expected string
	}
	tests := []test{
		{"rybryb", "rrbbyy"},
		{"vrvbvg", "rvvvbg"},
	}
	for _, test := range tests {
		got := rearrange(test.input)
		assert.Equal(t, test.expected, got)
	}
}
