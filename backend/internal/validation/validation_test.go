package validation

import "testing"

func TestNormalizeEmail(t *testing.T) {
	tests := []struct {
		in   string
		want string
		ok   bool
	}{
		{"budi@example.com", "budi@example.com", true},
		{"  Budi@Example.COM ", "budi@example.com", true},
		{"", "", false},
		{"budi", "", false},
		{"budi@", "", false},
		{"budi@example", "", false},
		{"Budi <budi@example.com>", "", false},
	}
	for _, tt := range tests {
		got, ok := NormalizeEmail(tt.in)
		if ok != tt.ok || got != tt.want {
			t.Errorf("NormalizeEmail(%q) = (%q, %v), mau (%q, %v)", tt.in, got, ok, tt.want, tt.ok)
		}
	}
}

func TestNormalizePhone(t *testing.T) {
	tests := []struct {
		in   string
		want string
		ok   bool
	}{
		{"081234567890", "+6281234567890", true},
		{"0812-3456-7890", "+6281234567890", true},
		{"+6281234567890", "+6281234567890", true},
		{"+62 812 3456 7890", "+6281234567890", true},
		{"", "", false},
		{"0212345678", "", false},
		{"08123", "", false},
		{"0812345678901234", "", false},
		{"08123abc7890", "", false},
		{"6281234567890", "", false},
	}
	for _, tt := range tests {
		got, ok := NormalizePhone(tt.in)
		if ok != tt.ok || got != tt.want {
			t.Errorf("NormalizePhone(%q) = (%q, %v), mau (%q, %v)", tt.in, got, ok, tt.want, tt.ok)
		}
	}
}
