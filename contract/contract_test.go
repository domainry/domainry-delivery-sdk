package contract_test

import (
	"encoding/json"
	"reflect"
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

func TestAcceptanceLoopCommandsRoundTripThroughThePublicContract(t *testing.T) {
	payloads := []contract.CommandPayload{
		&contract.AcceptanceEnvironmentReadyPayload{GitRevision: "git:accepted", EnvironmentRef: "acceptance://run-1", RuntimeURL: "http://127.0.0.1:4173"},
		&contract.AcceptanceBugReportPayload{GitRevision: "git:accepted", Title: "State disappears", Description: "The state disappears after navigation.", Expected: "State remains visible.", Actual: "State returns to pending.", Severity: "major"},
		&contract.AcceptanceBugTriagePayload{BugID: "bug-1", Outcome: "reproduced", Owner: "frontend", DeliveryUnitID: "feature-1", Note: "Reproduced.", EvidenceRefs: []string{"git:git:accepted#evidence:triage.md"}},
		&contract.AcceptanceBugFixReadyPayload{BugID: "bug-1", GitRevision: "git:fixed", EvidenceRefs: []string{"git:git:fixed#evidence:fix.md"}},
		&contract.AcceptanceBugResolutionPayload{BugID: "bug-1", Note: "Retest passed."},
		&contract.AcceptanceBugReopenPayload{BugID: "bug-1", Note: "Still failing."},
		&contract.AcceptanceConfirmPayload{GitRevision: "git:fixed", Note: "Acceptance complete."},
	}
	for index, payload := range payloads {
		command, err := contract.NewCommand("acceptance-loop", uint64(index+1), payload)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := contract.DecodeCommandPayload(command.Type, command.Payload)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(decoded, payload) {
			t.Fatalf("acceptance payload changed during command decode: got %#v, want %#v", decoded, payload)
		}
	}
}

func TestDevelopmentTodoCompletionRoundTripsThroughThePublicContract(t *testing.T) {
	payload := contract.DevelopmentTodoCompletePayload{
		DeliveryUnitID: "feature-1",
		TodoID:         "feature-1:backend_implementation:scenario:scenario-1",
		GitRevision:    "0123456789abcdef0123456789abcdef01234567",
		Summary:        "Implemented and verified the recovery scenario.",
		EvidenceRefs:   []string{"git:0123456789abcdef0123456789abcdef01234567#evidence:backend/handler.go"},
	}
	command, err := contract.NewCommand("development-agent", 9, payload)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := contract.DecodeCommandPayload(command.Type, command.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, &payload) {
		t.Fatalf("development Todo payload changed during command decode: got %#v, want %#v", decoded, &payload)
	}
}

func TestDevelopmentTodosInitializeAsOneOrderedBatch(t *testing.T) {
	payload := contract.DevelopmentTodosInitializePayload{
		DeliveryUnitID: "feature-1",
		Todos: []contract.DevelopmentTodoInitializeItem{
			{
				CapabilityID: "scenario-1-account-recovery",
				Category:     "business_flow",
				SourceKind:   "scenario",
				SourceID:     "scenario-1",
				Title:        "Recover an account",
				Detail:       "Model, implement, verify, and test the account recovery capability.",
				PhasePlan: []contract.DeliveryUnitPhase{
					"interaction_modeling",
					"domain_modeling",
					"model_verification",
					"backend_implementation",
					"frontend_convergence",
					"contract_verification",
					"journey_testing",
				},
			},
		},
	}
	command, err := contract.NewCommand("development-agent", 1, payload)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := contract.DecodeCommandPayload(command.Type, command.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, &payload) {
		t.Fatalf("development Todo batch changed during command decode: got %#v, want %#v", decoded, &payload)
	}
}

func TestFeatureRecordSourcesSurviveStrictCommandDecode(t *testing.T) {
	sourceIDs := []string{"conversation://conversation-1/message/message-1", "attachment://attachment-1"}
	payload := contract.FeatureDiscoveryReplacePayload{
		FeatureID: "feature-1", Code: "F-001", BaselineProductRevision: 1,
		Specification: contract.FeatureSpecification{
			Scenarios:  []contract.FeatureScenario{{ID: "scenario-1", SourceIDs: sourceIDs}},
			Impacts:    []contract.FeatureImpact{{ID: "impact-1", SourceIDs: sourceIDs}},
			Acceptance: []contract.FeatureAcceptanceScenario{{ID: "acceptance-1", SourceIDs: sourceIDs}},
		},
		Source: contract.FeatureSource{ConversationID: "conversation-1", RunID: "run-1", SourceIDs: sourceIDs},
	}
	command, err := contract.NewCommand("client-1", 0, payload)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := contract.DecodeCommandPayload(command.Type, command.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, &payload) {
		t.Fatalf("Feature sources changed during command decode: got %#v, want %#v", decoded, &payload)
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
