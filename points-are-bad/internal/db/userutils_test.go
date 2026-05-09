package db

import "testing"

func TestPhoneNumberIsValidFormat(t *testing.T) {
	tests := []struct {
		name        string
		phoneNumber string
		want        bool
	}{
		{name: "valid digits", phoneNumber: "447700900123", want: true},
		{name: "contains spaces", phoneNumber: "44 7700 900123", want: false},
		{name: "contains plus", phoneNumber: "+447700900123", want: false},
		{name: "empty", phoneNumber: "", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := phoneNumberIsValidFormat(tc.phoneNumber); got != tc.want {
				t.Fatalf("phoneNumberIsValidFormat(%q) = %t, want %t", tc.phoneNumber, got, tc.want)
			}
		})
	}
}
