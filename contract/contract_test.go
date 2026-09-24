package contract_test

import (
	"encoding/json"
	"testing"

	"github.com/domainry/domainry-delivery-sdk/contract"
)

func TestCommandRequiresIdempotencyAndAValidPayload(t *testing.T) {
	command := contract.Command{ClientID: "client-1", ExpectedRevision: 3, Type: contract.CommandQualityRecord, Payload: json.RawMessage(`{"result":"pass"}`)}
	if err := command.Validate(); err != nil {
		t.Fatal(err)
	}
	command.ClientID = ""
	if err := command.Validate(); err == nil {
		t.Fatal("command without client_id passed validation")
	}
}

func TestDescriptorRequiresRuntimeAudienceAndEveryCapability(t *testing.T) {
	descriptor := contract.Descriptor{
		ProtocolVersion: contract.ProtocolVersionV1,
		Mode:            contract.DeploymentModeModule,
		RuntimeID:       "runtime-dev",
		Capabilities: contract.Capabilities{
			ProductRead: true, ProductCommand: true,
			DeliveryRunRead: true, DeliveryRunCommand: true, AgentContext: true,
		},
		SupportedLocales: []string{"en", "zh"},
	}
	if err := descriptor.Validate(); err != nil {
		t.Fatal(err)
	}
	descriptor.RuntimeID = ""
	if err := descriptor.Validate(); err == nil {
		t.Fatal("descriptor without runtime audience passed validation")
	}
}
