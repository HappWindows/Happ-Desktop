package sub

import (
	"fmt"
	"net/url"
	"strings"
)

type NodeURI struct {
	Scheme   string
	Host     string
	Port     string
	Security string
}

var supported = map[string]bool{
	"vless":     true,
	"vmess":     true,
	"trojan":    true,
	"ss":        true,
	"hysteria2": true,
}

func ParseNodeURI(raw string) (NodeURI, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return NodeURI{}, err
	}
	scheme := strings.ToLower(u.Scheme)
	if !supported[scheme] {
		return NodeURI{}, fmt.Errorf("unsupported Happ scheme: %s", scheme)
	}
	sec := u.Query().Get("security")
	if sec == "" {
		sec = "tls"
	}
	return NodeURI{
		Scheme:   scheme,
		Host:     u.Hostname(),
		Port:     u.Port(),
		Security: sec,
	}, nil
}
