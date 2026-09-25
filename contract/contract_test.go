package contract_test

import (
	"encoding/json"
	"testing"

	"github.com/domainry/domainry-delivery-sdk/contract"
)

func TestCommandRequiresIdempotencyAndAValidPayload(t *testing.T) {
	command := contract.Command{ClientID: "client-1", ExpectedRevision: 3, Type: contract.CommandQualityRecord, Payload: json.RawMessage(`{
		"test_case_id":"test-1","git_revision":"0123456789abcdef0123456789abcdef01234567","result":"pass",
		"note":"verified","evidence_refs":["git://0123456789abcdef0123456789abcdef01234567/qa"],"failure_owner":""
	}`)}
	if err := command.Validate(); err != nil {
		t.Fatal(err)
	}
	command.ClientID = ""
	if err := command.Validate(); err == nil {
		t.Fatal("command without client_id passed validation")
	}
}

func TestCommandStrictlyDecodesThePayloadRegisteredForItsType(t *testing.T) {
	command := contract.Command{ClientID: "client-1", Type: contract.CommandFeatureConfirm, Payload: json.RawMessage(`{"feature_id":"feature-1","draft_version":2,"status":"confirmed"}`)}
	if err := command.Validate(); err == nil {
		t.Fatal("command with an unknown payload field passed validation")
	}

	typed, err := contract.NewCommand("client-2", 7, contract.FeatureConfirmPayload{FeatureID: "feature-1", DraftVersion: 2})
	if err != nil {
		t.Fatal(err)
	}
	if typed.Type != contract.CommandFeatureConfirm || typed.ClientID != "client-2" || typed.ExpectedRevision != 7 {
		t.Fatalf("typed command lost envelope identity: %#v", typed)
	}
}

func TestTypedPayloadValidationDoesNotInventDomainRequirements(t *testing.T) {
	_, err := contract.NewCommand("client-3", 2, contract.FeatureDeliveryStartPayload{
		FeatureID: "feature-1", FeatureRevision: 1, Name: "Delivery", Code: "F-001-RUN", Goal: "Ship the feature", TargetDate: "",
		Members: []contract.Member{{ID: "owner", Name: "Owner", Roles: []string{contract.RoleProductOwner, contract.RoleBusinessAcceptor, contract.RoleReleaseApprover}}},
	})
	if err != nil {
		t.Fatalf("optional target_date was rejected by the SDK transport contract: %v", err)
	}

	_, err = contract.NewCommand("client-4", 2, contract.FeatureDiscoveryReplacePayload{
		FeatureID: "feature-1", Code: "F-001", BaselineProductRevision: 1,
		Source: contract.FeatureSource{ConversationID: "conversation-1", RunID: "run-1", SourceIDs: []string{"conversation://conversation-1/run/run-1"}},
	})
	if err != nil {
		t.Fatalf("an intermediate discovery draft was rejected by the SDK transport contract: %v", err)
	}
}

func TestDescriptorRequiresRuntimeAudienceAndEveryCapability(t *testing.T) {
	descriptor := contract.Descriptor{
		ProtocolVersion: contract.ProtocolVersionV1,
		Mode:            contract.DeploymentModeModule,
		RuntimeID:       "runtime-dev",
		Capabilities: contract.Capabilities{
			ProductRead: true, ProductCommand: true,
			ConversationArchive: true, FeatureAttachment: true,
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
