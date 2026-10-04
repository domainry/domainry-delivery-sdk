package contract

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestModelRepairImpactSurvivesTypedCommandAndUnitRoundTrips(t *testing.T) {
	impact := ModelRepairImpact{BaselineGitRevision: strings.Repeat("a", 40), BaselineModelSHA256: strings.Repeat("b", 64),
		CurrentGitRevision: strings.Repeat("c", 40), CurrentModelSHA256: strings.Repeat("d", 64), SourceImpact: "permissions_only"}
	payload := DeliveryUnitModelVerifyPayload{DeliveryUnitID: "unit-1", Phase: DeliveryUnitPhase("model_verification"),
		GitRevision: impact.CurrentGitRevision, Summary: "Compared immutable sources", EvidenceRefs: []string{"git:model-proof"},
		BackendGuide: &BackendGuideEvidence{ModelSHA256: impact.CurrentModelSHA256}, ModelRepairImpact: &impact}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeCommandPayload(CommandUnitModelVerify, raw)
	if err != nil {
		t.Fatal(err)
	}
	expected := payload
	// DecodeCommandPayload returns the registered payload pointer.
	if !reflect.DeepEqual(decoded, &expected) {
		t.Fatalf("Typed command lost impact: %#v", decoded)
	}
	unit := DeliveryUnit{ID: "unit-1", ModelRepairImpact: &impact, ModelRepairImpactHistory: []ModelRepairImpact{impact}}
	raw, err = json.Marshal(unit)
	if err != nil {
		t.Fatal(err)
	}
	var restored DeliveryUnit
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(restored, unit) {
		t.Fatal("SDK read model lost current or historical impact")
	}
	payload.ModelRepairImpact.CurrentGitRevision = strings.Repeat("e", 40)
	if err := payload.Validate(); err == nil {
		t.Fatal("Typed command accepted a comparison for another source revision")
	}
}
