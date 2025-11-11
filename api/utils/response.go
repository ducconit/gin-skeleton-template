package utils

import (
	"app/validator"
	"errors"

	"github.com/ducconit/gobase/httputil"
	"github.com/gin-gonic/gin"
	validatorV10 "github.com/go-playground/validator/v10"

	"gorm.io/gorm"
)

func JsonError(c *gin.Context, err error) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		httputil.NotFound(c, "Record not found")
		return
	}
	// TODO: add more error types

	httputil.InternalServerError(c, "Oops! Something went wrong.")
}

func JsonValidationError(c *gin.Context, err error, messages ...map[string]string) {
	if e, ok := err.(validatorV10.ValidationErrors); ok && len(messages) > 0 {
		httputil.ValidationError(c, validator.FormatErrorWithCustomMessage(e, messages[0]), "Data is invalid")
		return
	}
	httputil.ValidationError(c, map[string]any{}, "Data is invalid")
}
