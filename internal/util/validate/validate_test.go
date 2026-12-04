package validate

import (
	"testing"

	"go-template-shrl/internal/shared/apperror"
)

func TestValidate_AllFieldsByJSONName(t *testing.T) {
	type req struct {
		FooID string `json:"foo_id" validate:"required"`
		Limit int    `json:"limit" validate:"min=1"`
	}

	err := NewValidator().Validate(req{})
	ae, ok := apperror.AsAppError(err)
	if !ok || ae.Reason != apperror.ErrInvalidPayload.Reason {
		t.Fatalf("want invalid_payload AppError, got %v", err)
	}
	if len(ae.Fields) != 2 || ae.Fields[0].Key != "foo_id" || ae.Fields[1].Key != "limit" {
		t.Fatalf("unexpected fields: %+v", ae.Fields)
	}

	if err := NewValidator().Validate(req{FooID: "x", Limit: 1}); err != nil {
		t.Fatalf("valid payload rejected: %v", err)
	}
}
