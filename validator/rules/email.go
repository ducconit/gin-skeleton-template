package rules

import (
	"net"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

var EmailRegex = regexp.MustCompile(`^[a-zA-Z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`)

func EmailValidate(fl validator.FieldLevel) bool {
	email := fl.Field().String()
	if email == "" || strings.TrimSpace(email) == "" {
		return true
	}
	params := fl.Param()
	var strict bool
	if params != "" {
		options := strings.Split(params, ",")
		for _, option := range options {
			if option == "strict" {
				strict = true
			}
		}
	}

	if len(email) > 50 {
		return false
	}

	if !EmailRegex.MatchString(email) {
		return false
	}
	if strict {
		// check dns
		if !HasDNSMXRecord(email) {
			return false
		}
	}
	return true
}

func GetDomainOfEmail(email string) string {
	if !strings.Contains(email, "@") {
		return ""
	}
	return strings.SplitN(email, "@", 2)[1]
}

func HasDNSMXRecord(email string) bool {
	domain := GetDomainOfEmail(email)
	if strings.TrimSpace(domain) == "" {
		return false
	}
	if _, err := net.LookupMX(domain); err != nil {
		return false
	}
	return true
}
