// Package contracttest contains reusable assertions for Delivery Binding
// implementations. It intentionally depends only on the public SDK.
package contracttest

import (
	"testing"

	deliverysdk "github.com/domainry/domainry-delivery-sdk"
)

func Descriptor(t *testing.T, binding deliverysdk.Binding, mode deliverysdk.DeploymentMode, runtimeID string) {
	t.Helper()
	descriptor := binding.Descriptor()
	if err := descriptor.Validate(); err != nil {
		t.Fatalf("invalid Delivery descriptor: %v", err)
	}
	if descriptor.Mode != mode || descriptor.RuntimeID != runtimeID {
		t.Fatalf("unexpected Delivery descriptor audience: %#v", descriptor)
	}
}
