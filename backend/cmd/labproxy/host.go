package main

import (
	"net"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

func splitPreviewHost(host, suffix string) (port int, sessionID string, ok bool) {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.ToLower(host)
	suffix = strings.ToLower(suffix)

	dotSuffix := "." + suffix
	if suffix == "" || !strings.HasSuffix(host, dotSuffix) {
		return 0, "", false
	}
	label := strings.TrimSuffix(host, dotSuffix)
	if label == "" || strings.Contains(label, ".") {
		return 0, "", false
	}
	if !strings.HasPrefix(label, "p") {
		return 0, "", false
	}

	portStr, idStr, found := strings.Cut(label[1:], "-")
	if !found {
		return 0, "", false
	}
	p, err := strconv.Atoi(portStr)
	if err != nil || !validPreviewPort(p) {
		return 0, "", false
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return 0, "", false
	}
	return p, id.String(), true
}
