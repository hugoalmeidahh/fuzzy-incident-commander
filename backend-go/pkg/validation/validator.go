package validation

import (
	"strings"

	"incident-commander/pkg/constants"

	"github.com/go-playground/validator/v10"
)

type Validator struct {
	validator *validator.Validate
}

func NewValidator() *Validator {
	v := validator.New()

	v.RegisterValidation("safe_string", validateSafeString)
	v.RegisterValidation("strong_password", validateStrongPassword)
	v.RegisterValidation("priority", validatePriority)
	v.RegisterValidation("status", validateStatus)
	v.RegisterValidation("role", validateRole)

	return &Validator{validator: v}
}

func (v *Validator) ValidateStruct(s interface{}) error {
	return v.validator.Struct(s)
}

func validateSafeString(fl validator.FieldLevel) bool {
	value := fl.Field().String()

	if containsDangerousChars(value) {
		return false
	}

	return true
}

func validateStrongPassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()

	if len(password) < constants.MinPasswordLength {
		return false
	}

	if len(password) > constants.MaxPasswordLength {
		return false
	}

	return true
}

func validatePriority(fl validator.FieldLevel) bool {
	priority := fl.Field().String()

	for _, p := range constants.ValidPriorities {
		if priority == p {
			return true
		}
	}

	return false
}

func validateStatus(fl validator.FieldLevel) bool {
	status := fl.Field().String()

	for _, s := range constants.ValidStatuses {
		if status == s {
			return true
		}
	}

	return false
}

func validateRole(fl validator.FieldLevel) bool {
	role := fl.Field().String()

	for _, r := range constants.ValidRoles {
		if role == r {
			return true
		}
	}

	return false
}

func containsDangerousChars(value string) bool {
	lowerValue := strings.ToLower(value)

	for _, char := range constants.DangerousChars {
		if strings.Contains(lowerValue, char) {
			return true
		}
	}

	return false
}
