package utils

import "testing"

func TestFormatCompanyName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"  abc company  ", "ABC COMPANY"},
		{"XYZ.LTD", "XYZ.LTD"},
		{"", ""},
	}

	for _, test := range tests {
		result := FormatCompanyName(test.input)
		if result != test.expected {
			t.Errorf("FormatCompanyName(%q) = %q, expected %q", test.input, result, test.expected)
		}
	}
}

func TestValidateCountry(t *testing.T) {
	tests := []struct {
		country  string
		expected bool
	}{
		{"China", true},
		{"china", true},
		{"USA", true},
		{"usa", true},
		{"France", false},
		{"", false},
	}

	for _, test := range tests {
		result := ValidateCountry(test.country)
		if result != test.expected {
			t.Errorf("ValidateCountry(%q) = %v, expected %v", test.country, result, test.expected)
		}
	}
}
