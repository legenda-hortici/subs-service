package validator

import (
	"context"
	"errors"
	"regexp"

	"github.com/go-playground/validator"
)

var global *validator.Validate

const (
	ErrInvalidFormat      = "invalid format"
	ErrFieldRequired      = "field is required"
	ErrFieldExceedsMaxLen = "field exceeds maximum length"
	ErrFieldBelowMinLen   = "field is below minimum length"
	ErrFieldExceedsMaxVal = "field exceeds maximum value"
	ErrFieldBelowMinVal   = "field is below minimum value"
	ErrUnknownValidation  = "unknown validation error"
)

func init() {
	SetValidator(New())
}

func New() *validator.Validate {
	v := validator.New()
	_ = v.RegisterValidation("tag", validateTag)

	return v
}

func SetValidator(v *validator.Validate) {
	global = v
}

func Validator() *validator.Validate {
	return global
}

func validateTag(fl validator.FieldLevel) bool {
	re, _ := regexp.Compile(`^#[a-z0-9_\-]+$`)
	return re.MatchString(fl.Field().String())
}

func Validate(ctx context.Context, structure any) error {
	return parseValidationErrors(Validator().StructCtx(ctx, structure))
}

func parseValidationErrors(err error) error {
	if err == nil {
		return nil
	}

	var vErrors validator.ValidationErrors
	ok := errors.As(err, &vErrors)
	if !ok || len(vErrors) == 0 {
		return nil
	}

	validationError := vErrors[0]
	var validationErrorDescription string
	switch validationError.Tag() {
	case "tag":
		validationErrorDescription = ErrInvalidFormat
	case "required":
		validationErrorDescription = ErrFieldRequired
	case "max":
		validationErrorDescription = ErrFieldExceedsMaxLen
	case "min":
		validationErrorDescription = ErrFieldBelowMinLen
	case "lt", "lte":
		validationErrorDescription = ErrFieldExceedsMaxVal
	case "gt", "gte":
		validationErrorDescription = ErrFieldBelowMinVal
	default:
		validationErrorDescription = ErrUnknownValidation
	}

	return errors.New(validationErrorDescription + ": " + validationError.Namespace())
}
