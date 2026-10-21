package contract

import (
	"testing"

	"github.com/domainry/domainry-foundation/apperror"
)

func TestErrorClassificationContract(t *testing.T) {
	err := &Error{Class: ErrorClassBadRequest, Code: "payload_invalid"}
	if got := apperror.KindOf(err); got != apperror.KindBadRequest {
		t.Fatalf("kind=%q", got)
	}
	if got := apperror.CodeOf(err); got != "delivery.payload_invalid" {
		t.Fatalf("code=%q", got)
	}
}
