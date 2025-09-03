package util

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
)

func SHA256(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func SHA256WithSalt(s, salt string) string { return SHA256(s + "|" + salt) }

// NormalizeIP returns a canonical string for IP hashing, supports nil.
func NormalizeIP(ip net.IP) string {
	if ip == nil {
		return ""
	}
	return ip.String()
}
