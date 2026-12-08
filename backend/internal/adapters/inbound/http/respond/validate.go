package respond

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = newValidator()

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" || name == "" {
			return fld.Name
		}
		return name
	})
	return v
}

// ValidateStruct validates struct tags via go-playground/validator and returns a
// map of JSON field names to human-readable errors when validation fails.
func ValidateStruct(dst interface{}) (map[string]string, string) {
	if dst == nil {
		return nil, ""
	}
	rv := reflect.ValueOf(dst)
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return nil, ""
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil, ""
	}

	err := validate.Struct(dst)
	if err == nil {
		return nil, ""
	}

	var ves validator.ValidationErrors
	if !errors.As(err, &ves) {
		return map[string]string{"body": err.Error()}, err.Error()
	}

	errs := make(map[string]string, len(ves))
	parts := make([]string, 0, len(ves))
	for _, fe := range ves {
		field := fe.Field()
		msg := formatFieldError(fe)
		errs[field] = msg
		parts = append(parts, fmt.Sprintf("%s %s", field, msg))
	}
	return errs, "Validation failed: " + strings.Join(parts, "; ")
}

// WriteValidationErrors writes a 400 Bad Request JSON response containing field-level validation errors.
func WriteValidationErrors(w http.ResponseWriter, errs map[string]string, message string) {
	if message == "" {
		message = "Validation failed"
	}
	WriteJSON(w, http.StatusBadRequest, APIResponse{
		Error:   true,
		Message: message,
		Errors:  errs,
	})
}

// DecodeAndValidate decodes a JSON request body into dst and runs struct validation.
// On failure, it writes a 400 JSON error response and returns false.
func DecodeAndValidate(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	if err := DecodeJSON(r, dst); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid request body")
		return false
	}
	if errs, msg := ValidateStruct(dst); len(errs) > 0 {
		WriteValidationErrors(w, errs, msg)
		return false
	}
	return true
}

func formatFieldError(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email address"
	case "min":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("must be at least %s characters", fe.Param())
		}
		return fmt.Sprintf("must be at least %s", fe.Param())
	case "max":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("must be at most %s characters", fe.Param())
		}
		return fmt.Sprintf("must be at most %s", fe.Param())
	case "gt":
		return fmt.Sprintf("must be greater than %s", fe.Param())
	case "gte":
		return fmt.Sprintf("must be at least %s", fe.Param())
	case "lt":
		return fmt.Sprintf("must be less than %s", fe.Param())
	case "lte":
		return fmt.Sprintf("must be at most %s", fe.Param())
	case "oneof":
		return fmt.Sprintf("must be one of: %s", fe.Param())
	case "eqfield":
		return fmt.Sprintf("must match %s", fe.Param())
	case "url":
		return "must be a valid URL"
	default:
		return fmt.Sprintf("failed %s validation", fe.Tag())
	}
}
