package hostfilter

import "testing"

func TestKeep(t *testing.T) {
	cases := []struct {
		hostname string
		want     bool
	}{
		{"vpn123456.opengw.net", true},
		{"vpn123", true},  // 6 characters
		{"abcdef", true},  // exactly 6 characters
		{"abcde", false},  // exactly 5 characters
		{"vpn12", false},  // 5 characters
		{"", false},       // empty
		{"   ", false},    // whitespace only
		{"public-vpn-123.opengw.net", false},
		{"public123", false},
		{"xxpublicxx", false}, // substring anywhere
		{"Public123", false},  // case-insensitive
		{"PUBLIC-VPN-1", false},
		{"  vpn123456  ", true}, // surrounding spaces trimmed
	}
	for _, c := range cases {
		if got := Keep(c.hostname); got != c.want {
			t.Errorf("Keep(%q) = %v, want %v", c.hostname, got, c.want)
		}
	}
}
