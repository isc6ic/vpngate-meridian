// Package hostfilter decides which upstream VPNGate hostnames are kept.
//
// A hostname is kept only when it is longer than 5 characters and does
// not contain the substring "public" (case-insensitive). The same rule is
// applied when parsing the upstream CSV, when merging incremental state,
// and when converting servers into mihomo proxy nodes, so filtered-out
// hostnames cannot leak back in through legacy state.
package hostfilter

import "strings"

// Keep reports whether hostname passes the filter.
func Keep(hostname string) bool {
	h := strings.TrimSpace(hostname)
	if len([]rune(h)) <= 5 {
		return false
	}
	return !strings.Contains(strings.ToLower(h), "public")
}
