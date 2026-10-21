package remote

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	deliverysdk "github.com/domainry/domainry-delivery-sdk"
)

func TestDecodeErrorUsesCanonicalResponseAndRestoresDeliveryContractCode(t *testing.T) {
	err := decodeErrorWithDecoder(400, json.NewDecoder(strings.NewReader(`{"code":"delivery.command_unknown","message":"localized","params":{"field":"type"},"request_id":"request-1"}`)))
	var deliveryError *deliverysdk.Error
	if !errors.As(err, &deliveryError) || deliveryError.Class != deliverysdk.ErrorClassBadRequest || deliveryError.Code != "command_unknown" || deliveryError.Message != "localized" || deliveryError.Details["field"] != "type" {
		t.Fatalf("error=%#v", err)
	}
}
