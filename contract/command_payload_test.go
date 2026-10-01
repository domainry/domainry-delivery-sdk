package contract

import "testing"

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

func TestReleaseDeployResultPayloadAcceptsCancellationWithoutFailureRouting(t *testing.T) {
	payload := ReleaseDeployResultPayload{
		ReleaseID: "REL-001", Outcome: DeploymentCancelled, EnvironmentRef: "production",
		ReceiptRef: "verdent://deployments/deploy-1/versions/version-1",
	}
	if err := payload.Validate(); err != nil {
		t.Fatalf("valid deployment cancellation was rejected: %v", err)
	}
}
