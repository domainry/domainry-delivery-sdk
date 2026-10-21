package contract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
)

// CommandPayload is implemented by every public Delivery mutation payload.
// The command key is carried by the Go type so callers cannot pair a typed
// request with a different command accidentally.
type CommandPayload interface {
	CommandType() string
	Validate() error
}

type EmptyPayload struct{}

func (EmptyPayload) Validate() error { return nil }

type ProductEngineeringMode string

const (
	ProductEngineeringInitialize          ProductEngineeringMode = "initialize"
	ProductEngineeringAdoptExistingSource ProductEngineeringMode = "adopt_existing_source"
)

type ProductEngineeringCreatePayload struct {
	Mode           ProductEngineeringMode `json:"mode"`
	SourceRevision string                 `json:"source_revision"`
	SourceRef      string                 `json:"source_ref"`
}

type ProductCreatePayload struct {
	Name        string                          `json:"name"`
	Code        string                          `json:"code"`
	Goal        string                          `json:"goal"`
	Industry    string                          `json:"industry"`
	Engineering ProductEngineeringCreatePayload `json:"engineering"`
	Story       ProductStory                    `json:"story"`
	Definition  ProductDefinition               `json:"definition"`
	Decisions   []ProductDecision               `json:"decisions"`
}

func (ProductCreatePayload) CommandType() string { return CommandProductCreate }
func (payload ProductCreatePayload) Validate() error {
	if err := requireText(payload.Name, payload.Code, payload.Goal, payload.Industry, string(payload.Engineering.Mode)); err != nil {
		return err
	}
	switch payload.Engineering.Mode {
	case ProductEngineeringInitialize:
		if strings.TrimSpace(payload.Engineering.SourceRevision) != "" || strings.TrimSpace(payload.Engineering.SourceRef) != "" {
			return fmt.Errorf("initialize mode cannot contain existing source evidence")
		}
		return nil
	case ProductEngineeringAdoptExistingSource:
		return requireText(payload.Engineering.SourceRevision, payload.Engineering.SourceRef)
	default:
		return fmt.Errorf("unsupported Product engineering mode %q", payload.Engineering.Mode)
	}
}

type ProductDeletePayload EmptyPayload

func (ProductDeletePayload) CommandType() string { return CommandProductDelete }
func (ProductDeletePayload) Validate() error     { return nil }

type ProductRestorePayload EmptyPayload

func (ProductRestorePayload) CommandType() string { return CommandProductRestore }
func (ProductRestorePayload) Validate() error     { return nil }

type ProductFrontendStartPayload EmptyPayload

func (ProductFrontendStartPayload) CommandType() string { return CommandProductFrontendStart }
func (ProductFrontendStartPayload) Validate() error     { return nil }

type ProductFrontendCompletePayload struct {
	CodeRevision      string `json:"code_revision"`
	ArtifactRef       string `json:"artifact_ref"`
	DesignContractRef string `json:"design_contract_ref"`
	LoginEntry        string `json:"login_entry"`
	ShellEntry        string `json:"shell_entry"`
	PreviewEntry      string `json:"preview_entry"`
}

func (ProductFrontendCompletePayload) CommandType() string {
	return CommandProductFrontendComplete
}
func (payload ProductFrontendCompletePayload) Validate() error {
	return requireText(payload.CodeRevision, payload.ArtifactRef, payload.DesignContractRef, payload.LoginEntry, payload.ShellEntry, payload.PreviewEntry)
}

type ProductFoundationStartPayload struct {
	ApplicationDeliverySHA256 string `json:"application_delivery_sha256"`
	IdempotencyKey            string `json:"idempotency_key"`
}

func (ProductFoundationStartPayload) CommandType() string { return CommandProductFoundationStart }
func (payload ProductFoundationStartPayload) Validate() error {
	return requireText(payload.ApplicationDeliverySHA256, payload.IdempotencyKey)
}

type ProductFoundationCompletePayload struct {
	ApplicationDeliverySHA256 string `json:"application_delivery_sha256"`
	FoundationReleaseSHA256   string `json:"foundation_release_sha256"`
	FoundationPackageSHA256   string `json:"foundation_package_sha256"`
	ModelSHA256               string `json:"model_sha256"`
	IdempotencyKey            string `json:"idempotency_key"`
	CodeRevision              string `json:"code_revision"`
	VerificationSHA256        string `json:"verification_sha256"`
	IdentityBaselineResult    string `json:"identity_baseline_result"`
}

func (ProductFoundationCompletePayload) CommandType() string {
	return CommandProductFoundationFinish
}
func (payload ProductFoundationCompletePayload) Validate() error {
	return requireText(payload.ApplicationDeliverySHA256, payload.FoundationReleaseSHA256, payload.FoundationPackageSHA256, payload.ModelSHA256, payload.IdempotencyKey, payload.CodeRevision, payload.VerificationSHA256, payload.IdentityBaselineResult)
}

type ProductFoundationFailPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (ProductFoundationFailPayload) CommandType() string { return CommandProductFoundationFail }
func (payload ProductFoundationFailPayload) Validate() error {
	return requireText(payload.Code, payload.Message)
}

type FeatureDiscoveryOpenPayload struct {
	FeatureID string `json:"feature_id"`
}

func (FeatureDiscoveryOpenPayload) CommandType() string { return CommandFeatureDiscoveryOpen }
func (payload FeatureDiscoveryOpenPayload) Validate() error {
	return requireText(payload.FeatureID)
}

type FeatureDiscoveryReplacePayload struct {
	FeatureID               string               `json:"feature_id"`
	Code                    string               `json:"code"`
	Title                   string               `json:"title"`
	Summary                 string               `json:"summary"`
	Priority                string               `json:"priority"`
	BaselineProductRevision uint64               `json:"baseline_product_revision"`
	Discovery               FeatureDiscovery     `json:"discovery"`
	Specification           FeatureSpecification `json:"specification"`
	Decisions               []FeatureDecision    `json:"decisions"`
	Source                  FeatureSource        `json:"source"`
}

func (FeatureDiscoveryReplacePayload) CommandType() string {
	return CommandFeatureDiscoveryReplace
}
func (payload FeatureDiscoveryReplacePayload) Validate() error {
	if payload.BaselineProductRevision == 0 {
		return fmt.Errorf("baseline_product_revision is required")
	}
	if len(payload.Source.SourceIDs) == 0 {
		return fmt.Errorf("source_ids are required")
	}
	return requireText(payload.FeatureID, payload.Code, payload.Source.ConversationID, payload.Source.RunID)
}

type FeatureDeletePayload struct {
	FeatureID string `json:"feature_id"`
}

func (FeatureDeletePayload) CommandType() string { return CommandFeatureDelete }
func (payload FeatureDeletePayload) Validate() error {
	return requireText(payload.FeatureID)
}

type FeatureConfirmPayload struct {
	FeatureID    string `json:"feature_id"`
	DraftVersion uint64 `json:"draft_version"`
}

func (FeatureConfirmPayload) CommandType() string { return CommandFeatureConfirm }
func (payload FeatureConfirmPayload) Validate() error {
	if payload.DraftVersion == 0 {
		return fmt.Errorf("draft_version is required")
	}
	return requireText(payload.FeatureID)
}

type FeatureRebasePayload struct {
	FeatureID       string `json:"feature_id"`
	FeatureRevision uint64 `json:"feature_revision"`
}

func (FeatureRebasePayload) CommandType() string { return CommandFeatureRebase }
func (payload FeatureRebasePayload) Validate() error {
	if payload.FeatureRevision == 0 {
		return fmt.Errorf("feature_revision is required")
	}
	return requireText(payload.FeatureID)
}

type FeatureDeliveryStartPayload struct {
	FeatureID       string   `json:"feature_id"`
	FeatureRevision uint64   `json:"feature_revision"`
	Name            string   `json:"name"`
	Code            string   `json:"code"`
	Goal            string   `json:"goal"`
	TargetDate      string   `json:"target_date"`
	Members         []Member `json:"members"`
}

func (FeatureDeliveryStartPayload) CommandType() string { return CommandFeatureDeliveryStart }
func (payload FeatureDeliveryStartPayload) Validate() error {
	if payload.FeatureRevision == 0 || len(payload.Members) == 0 {
		return fmt.Errorf("feature_revision and members are required")
	}
	return requireText(payload.FeatureID, payload.Name, payload.Code, payload.Goal)
}

type DeliveryUnitInteractionCompletePayload DeliveryUnitImplementationPayload
type DeliveryUnitModelCompletePayload DeliveryUnitImplementationPayload
type DeliveryUnitBackendCompletePayload DeliveryUnitImplementationPayload
type DeliveryUnitFrontendCompletePayload DeliveryUnitImplementationPayload

type DeliveryUnitImplementationPayload struct {
	DeliveryUnitID string            `json:"delivery_unit_id"`
	Phase          DeliveryUnitPhase `json:"phase"`
	GitRevision    string            `json:"git_revision"`
	Summary        string            `json:"summary"`
	EvidenceRefs   []string          `json:"evidence_refs"`
}

func (DeliveryUnitInteractionCompletePayload) CommandType() string {
	return CommandUnitInteractionComplete
}
func (payload DeliveryUnitInteractionCompletePayload) Validate() error {
	return DeliveryUnitImplementationPayload(payload).Validate()
}
func (DeliveryUnitModelCompletePayload) CommandType() string { return CommandUnitModelComplete }
func (payload DeliveryUnitModelCompletePayload) Validate() error {
	return DeliveryUnitImplementationPayload(payload).Validate()
}
func (DeliveryUnitBackendCompletePayload) CommandType() string {
	return CommandUnitBackendComplete
}
func (payload DeliveryUnitBackendCompletePayload) Validate() error {
	return DeliveryUnitImplementationPayload(payload).Validate()
}
func (DeliveryUnitFrontendCompletePayload) CommandType() string {
	return CommandUnitFrontendComplete
}
func (payload DeliveryUnitFrontendCompletePayload) Validate() error {
	return DeliveryUnitImplementationPayload(payload).Validate()
}
func (payload DeliveryUnitImplementationPayload) Validate() error {
	if len(payload.EvidenceRefs) == 0 {
		return fmt.Errorf("evidence_refs are required")
	}
	return requireText(payload.DeliveryUnitID, string(payload.Phase), payload.GitRevision, payload.Summary)
}

type DeliveryUnitModelVerifyPayload DeliveryUnitVerificationPayload
type DeliveryUnitContractVerifyPayload DeliveryUnitVerificationPayload
type DeliveryUnitJourneyCompletePayload DeliveryUnitVerificationPayload

type DeliveryUnitVerificationPayload struct {
	DeliveryUnitID    string                `json:"delivery_unit_id"`
	Phase             DeliveryUnitPhase     `json:"phase"`
	GitRevision       string                `json:"git_revision"`
	Summary           string                `json:"summary"`
	EvidenceRefs      []string              `json:"evidence_refs"`
	BackendGuide      *BackendGuideEvidence `json:"backend_guide"`
	ModelRepairImpact *ModelRepairImpact    `json:"model_repair_impact"`
}

func (DeliveryUnitModelVerifyPayload) CommandType() string { return CommandUnitModelVerify }
func (payload DeliveryUnitModelVerifyPayload) Validate() error {
	return DeliveryUnitVerificationPayload(payload).Validate()
}
func (DeliveryUnitContractVerifyPayload) CommandType() string {
	return CommandUnitContractVerify
}
func (payload DeliveryUnitContractVerifyPayload) Validate() error {
	return DeliveryUnitVerificationPayload(payload).Validate()
}
func (DeliveryUnitJourneyCompletePayload) CommandType() string {
	return CommandUnitJourneyComplete
}
func (payload DeliveryUnitJourneyCompletePayload) Validate() error {
	return DeliveryUnitVerificationPayload(payload).Validate()
}
func (payload DeliveryUnitVerificationPayload) Validate() error {
	if payload.BackendGuide == nil {
		return fmt.Errorf("backend_guide is required")
	}
	if len(payload.EvidenceRefs) == 0 {
		return fmt.Errorf("evidence_refs are required")
	}
	if impact := payload.ModelRepairImpact; impact != nil {
		if string(payload.Phase) != "model_verification" || impact.CurrentGitRevision != payload.GitRevision || impact.CurrentModelSHA256 != payload.BackendGuide.ModelSHA256 {
			return fmt.Errorf("model_repair_impact must bind the current model verification")
		}
		if err := requireText(impact.BaselineGitRevision, impact.BaselineModelSHA256); err != nil {
			return err
		}
		switch impact.SourceImpact {
		case "unchanged", "permissions_only", "implementation_contract":
		default:
			return fmt.Errorf("model_repair_impact source_impact is invalid")
		}
	}
	return requireText(payload.DeliveryUnitID, string(payload.Phase), payload.GitRevision, payload.Summary)
}

type DeliveryUnitGapReportPayload struct {
	DeliveryUnitID string            `json:"delivery_unit_id"`
	Phase          DeliveryUnitPhase `json:"phase"`
	GitRevision    string            `json:"git_revision"`
	Summary        string            `json:"summary"`
	EvidenceRefs   []string          `json:"evidence_refs"`
	Diagnostics    []GateDiagnostic  `json:"diagnostics"`
	FailureOwner   string            `json:"failure_owner"`
}

func (DeliveryUnitGapReportPayload) CommandType() string { return CommandUnitGapReport }
func (payload DeliveryUnitGapReportPayload) Validate() error {
	if len(payload.Diagnostics) == 0 || len(payload.EvidenceRefs) == 0 {
		return fmt.Errorf("diagnostics and evidence_refs are required")
	}
	return requireText(payload.DeliveryUnitID, string(payload.Phase), payload.GitRevision, payload.Summary, payload.FailureOwner)
}

type ProductRevisionRecordPayload struct {
	Content      ProductRevisionContent `json:"content"`
	EvidenceRef  string                 `json:"evidence_ref"`
	CodeRevision string                 `json:"code_revision"`
	ModelSHA256  string                 `json:"model_sha256"`
}

func (ProductRevisionRecordPayload) CommandType() string { return CommandProductRevisionRecord }
func (payload ProductRevisionRecordPayload) Validate() error {
	return requireText(payload.EvidenceRef, payload.CodeRevision, payload.ModelSHA256)
}

type QualityRecordPayload struct {
	TestCaseID   string      `json:"test_case_id"`
	GitRevision  string      `json:"git_revision"`
	Result       CheckResult `json:"result"`
	Note         string      `json:"note"`
	EvidenceRefs []string    `json:"evidence_refs"`
	FailureOwner string      `json:"failure_owner"`
}

func (QualityRecordPayload) CommandType() string { return CommandQualityRecord }
func (payload QualityRecordPayload) Validate() error {
	if len(payload.EvidenceRefs) == 0 {
		return fmt.Errorf("evidence_refs are required")
	}
	return requireText(payload.TestCaseID, payload.GitRevision, string(payload.Result), payload.Note)
}

type AcceptanceEnvironmentReadyPayload struct {
	GitRevision    string `json:"git_revision"`
	EnvironmentRef string `json:"environment_ref"`
	RuntimeURL     string `json:"runtime_url"`
}

func (AcceptanceEnvironmentReadyPayload) CommandType() string {
	return CommandAcceptanceEnvironmentReady
}
func (payload AcceptanceEnvironmentReadyPayload) Validate() error {
	return requireText(payload.GitRevision, payload.EnvironmentRef, payload.RuntimeURL)
}

type AcceptanceBugReportPayload struct {
	GitRevision  string   `json:"git_revision"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	Expected     string   `json:"expected"`
	Actual       string   `json:"actual"`
	Severity     string   `json:"severity"`
	EvidenceRefs []string `json:"evidence_refs"`
}

func (AcceptanceBugReportPayload) CommandType() string { return CommandAcceptanceBugReport }
func (payload AcceptanceBugReportPayload) Validate() error {
	return requireText(payload.GitRevision, payload.Title, payload.Description, payload.Expected, payload.Actual, payload.Severity)
}

type AcceptanceBugTriagePayload struct {
	BugID          string   `json:"bug_id"`
	Outcome        string   `json:"outcome"`
	Owner          string   `json:"owner"`
	DeliveryUnitID string   `json:"delivery_unit_id"`
	Note           string   `json:"note"`
	EvidenceRefs   []string `json:"evidence_refs"`
}

func (AcceptanceBugTriagePayload) CommandType() string { return CommandAcceptanceBugTriage }
func (payload AcceptanceBugTriagePayload) Validate() error {
	if len(payload.EvidenceRefs) == 0 {
		return fmt.Errorf("evidence_refs are required")
	}
	return requireText(payload.BugID, payload.Outcome, payload.Note)
}

type AcceptanceBugFixReadyPayload struct {
	BugID        string   `json:"bug_id"`
	GitRevision  string   `json:"git_revision"`
	EvidenceRefs []string `json:"evidence_refs"`
}

func (AcceptanceBugFixReadyPayload) CommandType() string { return CommandAcceptanceBugFixReady }
func (payload AcceptanceBugFixReadyPayload) Validate() error {
	if len(payload.EvidenceRefs) == 0 {
		return fmt.Errorf("evidence_refs are required")
	}
	return requireText(payload.BugID, payload.GitRevision)
}

type AcceptanceBugResolutionPayload struct {
	BugID        string   `json:"bug_id"`
	Note         string   `json:"note"`
	EvidenceRefs []string `json:"evidence_refs"`
}

func (AcceptanceBugResolutionPayload) CommandType() string { return CommandAcceptanceBugResolve }
func (payload AcceptanceBugResolutionPayload) Validate() error {
	return requireText(payload.BugID, payload.Note)
}

type AcceptanceBugReopenPayload AcceptanceBugResolutionPayload

func (AcceptanceBugReopenPayload) CommandType() string { return CommandAcceptanceBugReopen }
func (payload AcceptanceBugReopenPayload) Validate() error {
	return requireText(payload.BugID, payload.Note)
}

type AcceptanceConfirmPayload struct {
	GitRevision string `json:"git_revision"`
	Note        string `json:"note"`
}

func (AcceptanceConfirmPayload) CommandType() string { return CommandAcceptanceConfirm }
func (payload AcceptanceConfirmPayload) Validate() error {
	return requireText(payload.GitRevision, payload.Note)
}

type ReleaseCheckInput struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Required bool   `json:"required"`
}

type ReleaseChecksReplacePayload struct {
	EnvironmentRef string              `json:"environment_ref"`
	Checks         []ReleaseCheckInput `json:"checks"`
}

func (ReleaseChecksReplacePayload) CommandType() string { return CommandReleaseChecksReplace }
func (payload ReleaseChecksReplacePayload) Validate() error {
	if len(payload.Checks) == 0 {
		return fmt.Errorf("checks are required")
	}
	return requireText(payload.EnvironmentRef)
}

type ReleaseCheckRecordPayload struct {
	CheckID      string             `json:"check_id"`
	Status       ReleaseCheckStatus `json:"status"`
	Note         string             `json:"note"`
	EvidenceRefs []string           `json:"evidence_refs"`
}

func (ReleaseCheckRecordPayload) CommandType() string { return CommandReleaseCheckRecord }
func (payload ReleaseCheckRecordPayload) Validate() error {
	if len(payload.EvidenceRefs) == 0 {
		return fmt.Errorf("evidence_refs are required")
	}
	return requireText(payload.CheckID, string(payload.Status), payload.Note)
}

type ReleasePreparePayload struct {
	Version        string `json:"version"`
	EnvironmentRef string `json:"environment_ref"`
}

func (ReleasePreparePayload) CommandType() string { return CommandReleasePrepare }
func (payload ReleasePreparePayload) Validate() error {
	return requireText(payload.Version, payload.EnvironmentRef)
}

type ReleaseApprovePayload struct {
	ReleaseID string `json:"release_id"`
}

func (ReleaseApprovePayload) CommandType() string { return CommandReleaseApprove }
func (payload ReleaseApprovePayload) Validate() error {
	return requireText(payload.ReleaseID)
}

type ReleaseReissuePayload struct {
	ReleaseID string `json:"release_id"`
}

func (ReleaseReissuePayload) CommandType() string { return CommandReleaseReissue }
func (payload ReleaseReissuePayload) Validate() error {
	return requireText(payload.ReleaseID)
}

type ReleaseDeployResultPayload struct {
	ReleaseID      string                `json:"release_id"`
	Outcome        DeploymentOutcome     `json:"outcome"`
	EnvironmentRef string                `json:"environment_ref"`
	LaunchURL      string                `json:"launch_url"`
	ReceiptRef     string                `json:"receipt_ref"`
	FailureKind    DeploymentFailureKind `json:"failure_kind"`
	FailureOwner   string                `json:"failure_owner"`
	DeliveryUnitID string                `json:"delivery_unit_id"`
	Diagnostics    []GateDiagnostic      `json:"diagnostics"`
}

func (ReleaseDeployResultPayload) CommandType() string { return CommandReleaseDeployResult }
func (payload ReleaseDeployResultPayload) Validate() error {
	if err := requireText(payload.ReleaseID, string(payload.Outcome), payload.EnvironmentRef, payload.ReceiptRef); err != nil {
		return err
	}
	switch {
	case payload.Outcome == DeploymentFailure && payload.FailureKind == DeploymentFailureSource:
		if len(payload.Diagnostics) == 0 {
			return fmt.Errorf("diagnostics are required for a source deployment failure")
		}
		return requireText(payload.FailureOwner, payload.DeliveryUnitID)
	case payload.Outcome == DeploymentFailure && payload.FailureKind == DeploymentFailurePlatform:
		if payload.FailureOwner != "" || payload.DeliveryUnitID != "" || len(payload.Diagnostics) != 0 {
			return fmt.Errorf("platform deployment failure cannot contain source repair fields")
		}
		return nil
	case payload.Outcome == DeploymentFailure:
		return fmt.Errorf("failure_kind is required for a failed deployment")
	case payload.FailureKind != "" || payload.FailureOwner != "" || payload.DeliveryUnitID != "" || len(payload.Diagnostics) != 0:
		return fmt.Errorf("non-failed deployment cannot contain failure routing fields")
	default:
		return nil
	}
}

type ReleaseReconcilePayload struct {
	ReleaseID  string            `json:"release_id"`
	Outcome    DeploymentOutcome `json:"outcome"`
	LaunchURL  string            `json:"launch_url"`
	ReceiptRef string            `json:"receipt_ref"`
}

func (ReleaseReconcilePayload) CommandType() string { return CommandReleaseReconcile }
func (payload ReleaseReconcilePayload) Validate() error {
	return requireText(payload.ReleaseID, string(payload.Outcome))
}

var payloadFactories = map[string]func() CommandPayload{
	CommandProductCreate:              func() CommandPayload { return &ProductCreatePayload{} },
	CommandProductDelete:              func() CommandPayload { return &ProductDeletePayload{} },
	CommandProductRestore:             func() CommandPayload { return &ProductRestorePayload{} },
	CommandProductFrontendStart:       func() CommandPayload { return &ProductFrontendStartPayload{} },
	CommandProductFrontendComplete:    func() CommandPayload { return &ProductFrontendCompletePayload{} },
	CommandProductFoundationStart:     func() CommandPayload { return &ProductFoundationStartPayload{} },
	CommandProductFoundationFinish:    func() CommandPayload { return &ProductFoundationCompletePayload{} },
	CommandProductFoundationFail:      func() CommandPayload { return &ProductFoundationFailPayload{} },
	CommandFeatureDiscoveryOpen:       func() CommandPayload { return &FeatureDiscoveryOpenPayload{} },
	CommandFeatureDiscoveryReplace:    func() CommandPayload { return &FeatureDiscoveryReplacePayload{} },
	CommandFeatureDelete:              func() CommandPayload { return &FeatureDeletePayload{} },
	CommandFeatureConfirm:             func() CommandPayload { return &FeatureConfirmPayload{} },
	CommandFeatureRebase:              func() CommandPayload { return &FeatureRebasePayload{} },
	CommandFeatureDeliveryStart:       func() CommandPayload { return &FeatureDeliveryStartPayload{} },
	CommandUnitInteractionComplete:    func() CommandPayload { return &DeliveryUnitInteractionCompletePayload{} },
	CommandUnitModelComplete:          func() CommandPayload { return &DeliveryUnitModelCompletePayload{} },
	CommandUnitModelVerify:            func() CommandPayload { return &DeliveryUnitModelVerifyPayload{} },
	CommandUnitBackendComplete:        func() CommandPayload { return &DeliveryUnitBackendCompletePayload{} },
	CommandUnitFrontendComplete:       func() CommandPayload { return &DeliveryUnitFrontendCompletePayload{} },
	CommandUnitContractVerify:         func() CommandPayload { return &DeliveryUnitContractVerifyPayload{} },
	CommandUnitGapReport:              func() CommandPayload { return &DeliveryUnitGapReportPayload{} },
	CommandUnitJourneyComplete:        func() CommandPayload { return &DeliveryUnitJourneyCompletePayload{} },
	CommandProductRevisionRecord:      func() CommandPayload { return &ProductRevisionRecordPayload{} },
	CommandQualityRecord:              func() CommandPayload { return &QualityRecordPayload{} },
	CommandAcceptanceEnvironmentReady: func() CommandPayload { return &AcceptanceEnvironmentReadyPayload{} },
	CommandAcceptanceBugReport:        func() CommandPayload { return &AcceptanceBugReportPayload{} },
	CommandAcceptanceBugTriage:        func() CommandPayload { return &AcceptanceBugTriagePayload{} },
	CommandAcceptanceBugFixReady:      func() CommandPayload { return &AcceptanceBugFixReadyPayload{} },
	CommandAcceptanceBugResolve:       func() CommandPayload { return &AcceptanceBugResolutionPayload{} },
	CommandAcceptanceBugReopen:        func() CommandPayload { return &AcceptanceBugReopenPayload{} },
	CommandAcceptanceConfirm:          func() CommandPayload { return &AcceptanceConfirmPayload{} },
	CommandReleaseChecksReplace:       func() CommandPayload { return &ReleaseChecksReplacePayload{} },
	CommandReleaseCheckRecord:         func() CommandPayload { return &ReleaseCheckRecordPayload{} },
	CommandReleasePrepare:             func() CommandPayload { return &ReleasePreparePayload{} },
	CommandReleaseReissue:             func() CommandPayload { return &ReleaseReissuePayload{} },
	CommandReleaseApprove:             func() CommandPayload { return &ReleaseApprovePayload{} },
	CommandReleaseDeployResult:        func() CommandPayload { return &ReleaseDeployResultPayload{} },
	CommandReleaseReconcile:           func() CommandPayload { return &ReleaseReconcilePayload{} },
}

// CommandTypes returns every command accepted by the public Delivery contract
// in stable order so hosts can verify that their domain catalog does not drift
// from transport validation.
func CommandTypes() []string {
	commands := make([]string, 0, len(payloadFactories))
	for command := range payloadFactories {
		commands = append(commands, command)
	}
	slices.Sort(commands)
	return commands
}

// NewCommand builds a command from a typed payload and validates the complete
// public request before it crosses a transport boundary.
func NewCommand(clientID string, expectedRevision uint64, payload CommandPayload) (Command, error) {
	if payload == nil {
		return Command{}, &Error{Class: ErrorClassBadRequest, Code: "payload_invalid", Message: "Command payload is required."}
	}
	if err := payload.Validate(); err != nil {
		return Command{}, payloadError(err)
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return Command{}, payloadError(err)
	}
	command := Command{ClientID: clientID, ExpectedRevision: expectedRevision, Type: payload.CommandType(), Payload: raw}
	if err := command.Validate(); err != nil {
		return Command{}, err
	}
	return command, nil
}

// DecodeCommandPayload strictly decodes the payload registered for commandType.
// Unknown fields, non-object JSON and trailing values are rejected.
func DecodeCommandPayload(commandType string, raw json.RawMessage) (CommandPayload, error) {
	factory, ok := payloadFactories[strings.TrimSpace(commandType)]
	if !ok {
		return nil, &Error{Class: ErrorClassBadRequest, Code: "command_unknown", Message: "The Delivery command is not supported."}
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' || !json.Valid(trimmed) {
		return nil, &Error{Class: ErrorClassBadRequest, Code: "payload_invalid", Message: "Command payload must be one JSON object."}
	}
	payload := factory()
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(payload); err != nil {
		return nil, payloadError(err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return nil, &Error{Class: ErrorClassBadRequest, Code: "payload_invalid", Message: "Command payload must contain exactly one JSON object."}
	}
	if err := payload.Validate(); err != nil {
		return nil, payloadError(err)
	}
	return payload, nil
}

func requireText(values ...string) error {
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("required command payload text is missing")
		}
	}
	return nil
}

func payloadError(err error) error {
	return &Error{Class: ErrorClassBadRequest, Code: "payload_invalid", Message: "Command payload does not match the typed Delivery contract.", Details: map[string]any{"reason": err.Error()}}
}

// ModelRepairImpact is a System Runner comparison of immutable model sources.
type ModelRepairImpact struct {
	BaselineGitRevision string `json:"baseline_git_revision"`
	BaselineModelSHA256 string `json:"baseline_model_sha256"`
	CurrentGitRevision  string `json:"current_git_revision"`
	CurrentModelSHA256  string `json:"current_model_sha256"`
	SourceImpact        string `json:"source_impact"`
}
