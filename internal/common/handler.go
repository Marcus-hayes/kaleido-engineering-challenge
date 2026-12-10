package common

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

type ErrorResponse struct {
	Error   string            `json:"error"`
	Details map[string]string `json:"details"`
}

func FormatValidationErrors(err error) map[string]string {
	result := make(map[string]string)
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return result
	}

	for _, fieldErr := range validationErrors {
		field := fieldErr.Field()
		switch fieldErr.Tag() {
		case "required":
			result[field] = "This field is required"
		case "min":
			result[field] = fmt.Sprintf(
				"Must be at least %s characters",
				fieldErr.Param(),
			)
		case "max":
			result[field] = fmt.Sprintf(
				"Must be no more than %s characters",
				fieldErr.Param(),
			)
		case "email":
			result[field] = "Must be a valid email address"
		case "uuid":
			result[field] = "Must be a valid UUID"
		case "oneof":
			result[field] = fmt.Sprintf(
				"Must be one of: %s",
				strings.ReplaceAll(fieldErr.Param(), " ", ", "),
			)
		default:
			result[field] = "Invalid value"
		}
	}

	return result
}
