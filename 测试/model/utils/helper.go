package utils

import "strings"

// FormatCompanyName 格式化公司名称
func FormatCompanyName(name string) string {
	return strings.ToUpper(strings.TrimSpace(name))
}

// ValidateCountry 验证国家名称
func ValidateCountry(country string) bool {
	validCountries := []string{"China", "USA", "UK", "Japan", "Germany"}
	for _, valid := range validCountries {
		if strings.EqualFold(country, valid) {
			return true
		}
	}
	return false
}
