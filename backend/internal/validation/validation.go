package validation

import (
	"net/mail"
	"strings"
)

func NormalizeEmail(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" || len(s) > 254 {
		return "", false
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s {
		return "", false
	}
	domain := s[strings.LastIndex(s, "@")+1:]
	if !strings.Contains(domain, ".") {
		return "", false
	}
	return s, true
}

func NormalizePhone(s string) (string, bool) {
	s = strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(s))

	var rest string
	switch {
	case strings.HasPrefix(s, "+62"):
		rest = s[3:]
	case strings.HasPrefix(s, "08"):
		rest = s[1:]
	default:
		return "", false
	}

	if len(rest) < 9 || len(rest) > 12 || rest[0] != '8' {
		return "", false
	}
	for _, c := range rest {
		if c < '0' || c > '9' {
			return "", false
		}
	}
	return "+62" + rest, true
}
