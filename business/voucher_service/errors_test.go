package voucher_service_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"promo-engine/business"
)

func TestRequestValidationError_Error(t *testing.T) {
	err := &business.RequestValidationError{
		Issues: []business.RequestValidationIssue{
			{
				Code:    business.RequestValidationCodeRequired,
				Field:   "code",
				Message: "can not be empty",
			},
			{
				Code:    business.RequestValidationCodeInvalidValue,
				Field:   "discount_type",
				Message: "must be flat or percent",
			},
		},
	}

	msg := err.Error()

	assert.Contains(t, msg, "2 issues")
	assert.True(t, strings.Contains(msg, "code") && strings.Contains(msg, "discount_type"))
}

func TestRequestValidationError_SingleIssue(t *testing.T) {
	err := &business.RequestValidationError{
		Issues: []business.RequestValidationIssue{
			{
				Code:    business.RequestValidationCodeRequired,
				Field:   "user_id",
				Message: "can not be empty",
			},
		},
	}

	assert.Contains(t, err.Error(), "1 issues")
}
