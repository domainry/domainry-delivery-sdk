package contract

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestProductCreateEngineeringModeSurvivesStrictDecode(t *testing.T) {
	sourceRevision := "workspace-" + strings.Repeat("a", 64)
	tests := []ProductEngineeringCreatePayload{
		{Mode: ProductEngineeringInitialize},
		{
			Mode:           ProductEngineeringAdoptExistingSource,
			SourceRevision: sourceRevision,
			SourceRef:      "source://workspace-snapshot/" + sourceRevision,
		},
	}
	for _, engineering := range tests {
		payload := ProductCreatePayload{
			Name: "Pioneer", Code: "Pioneer", Goal: "Recover implemented requirements", Industry: "Software",
			Engineering: engineering,
		}
		command, err := NewCommand("create-product", 0, payload)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := DecodeCommandPayload(command.Type, command.Payload)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(decoded, &payload) {
			t.Fatalf("Product create changed during strict decode: got %#v, want %#v", decoded, &payload)
		}
	}
}

func TestFoundationCompleteUsesWorkspaceSnapshotEvidence(t *testing.T) {
	payload := ProductFoundationCompletePayload{
		ApplicationDeliverySHA256: strings.Repeat("a", 64),
		FoundationReleaseSHA256:   strings.Repeat("b", 64),
		FoundationPackageSHA256:   strings.Repeat("c", 64),
		ModelSHA256:               strings.Repeat("d", 64),
		IdempotencyKey:            strings.Repeat("e", 64),
		CodeRevision:              "workspace-0123456789abcdef",
		VerificationSHA256:        strings.Repeat("f", 64),
		IdentityBaselineResult:    "passed",
	}
	command, err := NewCommand("foundation-complete", 3, payload)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeCommandPayload(command.Type, command.Payload)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := decoded.(*ProductFoundationCompletePayload)
	if !ok || *got != payload {
		t.Fatalf("Foundation completion changed during strict decode: got %#v, want %#v", decoded, &payload)
	}
}

func TestEngineeringPreparationAndFailureDispositionRoundTrip(t *testing.T) {
	design := ProductEngineeringPrepareCompletePayload{
		CodeRevision: "workspace:preparation", ArtifactRef: "artifact://preparation",
		DesignContractRef: "evidence://design", LoginEntry: "frontend/login.tsx",
		ShellEntry: "frontend/shell.tsx", PreviewEntry: "frontend/dist/index.html",
		Model:             json.RawMessage(`{"schema_version":1}`),
		Capabilities:      []string{"knowledge"},
		ModuleDeployments: []FoundationModuleDeployment{{Capability: "knowledge", Mode: DeploymentModeModule}},
	}
	command, err := NewCommand("engineering-preparation", 5, design)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeCommandPayload(command.Type, command.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, &design) {
		t.Fatalf("Foundation design changed during strict decode: got %#v, want %#v", decoded, &design)
	}

	failure := ProductFoundationFailPayload{Code: "plane_rejected", Message: "Revise the design.", Disposition: "revise_design"}
	command, err = NewCommand("foundation-failure", 7, failure)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err = DecodeCommandPayload(command.Type, command.Payload)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, &failure) {
		t.Fatalf("Foundation failure changed during strict decode: got %#v, want %#v", decoded, &failure)
	}
}

func TestReleaseDeployResultPayloadRequiresFailureClassification(t *testing.T) {
	payload := ReleaseDeployResultPayload{
		ReleaseID: "REL-001", Outcome: DeploymentFailure, EnvironmentRef: "production",
		ReceiptRef:  "verdent://deployments/deploy-1/versions/version-1",
		FailureKind: DeploymentFailureSource, FailureOwner: "backend", DeliveryUnitID: "unit-1",
		Diagnostics: []GateDiagnostic{{
			Code: "cloud_deployment_build_failed", Severity: "error", Path: "backend",
			Message: "go build failed", Owner: "backend", Category: "cloud_build",
		}},
	}
	if err := payload.Validate(); err != nil {
		t.Fatalf("valid source failure was rejected: %v", err)
	}

	payload.FailureKind = ""
	if err := payload.Validate(); err == nil {
		t.Fatal("unclassified deployment failure was accepted")
	}
}

func TestReleaseReissueCommandRoundTripsThroughPublicContract(t *testing.T) {
	payload := ReleaseReissuePayload{ReleaseID: "REL-001"}
	command, err := NewCommand("release-reissue", 72, payload)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeCommandPayload(command.Type, command.Payload)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := decoded.(*ReleaseReissuePayload)
	if !ok || *got != payload {
		t.Fatalf("Release reissue changed during strict decode: got %#v, want %#v", decoded, &payload)
	}
}

func TestReleaseDeployResultPayloadAcceptsCancellationWithoutFailureRouting(t *testing.T) {
	payload := ReleaseDeployResultPayload{
		ReleaseID: "REL-001", Outcome: DeploymentCancelled, EnvironmentRef: "production",
		ReceiptRef: "verdent://deployments/deploy-1/versions/version-1",
	}
	if err := payload.Validate(); err != nil {
		t.Fatalf("valid deployment cancellation was rejected: %v", err)
	}
}
