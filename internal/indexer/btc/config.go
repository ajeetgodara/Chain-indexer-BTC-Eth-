package btc

import (
	"log"
	"net/url"

	"github.com/btcsuite/btcd/rpcclient"
)

func ParseBTCURL(rawURL string) *rpcclient.ConnConfig {
	u, err := url.Parse(rawURL)
	if err != nil {
		log.Fatalf("Invalid BTC RPC URL: %v", err)
	}

	user := "user" // Default to avoid cookie file search
	pass := "pass"
	if u.User != nil {
		user = u.User.Username()
		p, set := u.User.Password()
		if set {
			pass = p
		}
	}

	host := u.Host
	if u.Scheme == "https" && u.Port() == "" {
		if !containsPort(host) {
			host = host + ":443"
		}
	} else if u.Scheme == "http" && u.Port() == "" {
		if !containsPort(host) {
			host = host + ":8332"
		}
	}

	return &rpcclient.ConnConfig{
		Host:         host,
		User:         user,
		Pass:         pass,
		HTTPPostMode: true,
		DisableTLS:   u.Scheme == "http",
	}
}

func containsPort(host string) bool {
	for i := len(host) - 1; i >= 0; i-- {
		if host[i] == ':' {
			return true
		}
		if host[i] == ']' {
			return false
		}
	}
	return false
}
