package model

import "testing"

func TestCompanyTypeCorrect(t *testing.T) {
	c := Company{
		ID:      12345,
		Name:    "ABCD.LTD",
		Country: "China",
	}

	companyType := c.GetCompanyType()

	if companyType != "Limited Liability Company" {
		t.Errorf("Expected 'Limited Liability Company', got '%s'", companyType)
	}
}
