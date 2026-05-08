package db

import "testing"

func TestEmailIsValidFormat(t *testing.T) {
	tests := []struct {
		name  string
		email string
		want  bool
	}{
		{name: "valid address", email: "user@example.com", want: true},
		{name: "missing domain", email: "user@", want: false},
		{name: "missing local part", email: "@example.com", want: false},
		{name: "missing at symbol", email: "user.example.com", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := emailIsValidFormat(tc.email); got != tc.want {
				t.Fatalf("emailIsValidFormat(%q) = %t, want %t", tc.email, got, tc.want)
			}
		})
	}
}
