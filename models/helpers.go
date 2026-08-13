package models

import (
	"strconv"
	"strings"
)

func SplitTags(s string) []string {
	if strings.TrimSpace(s) == "" {
		return []string{}
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func JoinTags(tags []string) string {
	return strings.Join(tags, ",")
}

// IDsToCSV joins user IDs with commas (for TicketHistory snapshots).
func IDsToCSV(ids []uint) string {
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, strconv.FormatUint(uint64(id), 10))
	}
	return strings.Join(parts, ",")
}

// CSVToIDs parses a comma-separated list of user IDs.
func CSVToIDs(s string) []uint {
	if strings.TrimSpace(s) == "" {
		return []uint{}
	}
	var out []uint
	for _, p := range strings.Split(s, ",") {
		if n, err := strconv.ParseUint(strings.TrimSpace(p), 10, 64); err == nil {
			out = append(out, uint(n))
		}
	}
	return out
}
