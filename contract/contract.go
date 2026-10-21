package contract

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/domainry/domainry-foundation/apperror"
)

const ProtocolVersionV1 = "domainry-delivery-protocol-v1"

const (
	CommandProductCreate              = "product.create"
	CommandProductDelete              = "product.delete"
	CommandProductRestore             = "product.restore"
	CommandProductFrontendStart       = "product.engineering.frontend.start"
	CommandProductFrontendComplete    = "product.engineering.frontend.complete"
	CommandProductFoundationStart     = "product.engineering.foundation.started"
	CommandProductFoundationFinish    = "product.engineering.foundation.completed"
	CommandProductFoundationFail      = "product.engineering.foundation.failed"
	CommandFeatureDiscoveryOpen       = "feature.discovery.open"
	CommandFeatureDiscoveryReplace    = "feature.discovery.replace"
	CommandFeatureDelete              = "feature.delete"
	CommandFeatureConfirm             = "feature.confirm"
	CommandFeatureRebase              = "feature.rebase"
	CommandFeatureDeliveryStart       = "feature.delivery.start"
	CommandUnitInteractionComplete    = "delivery_unit.interaction.complete"
	CommandUnitModelComplete          = "delivery_unit.model.complete"
	CommandUnitModelVerify            = "delivery_unit.model.verify"
	CommandUnitBackendComplete        = "delivery_unit.backend.complete"
	CommandUnitFrontendComplete       = "delivery_unit.frontend.complete"
	CommandUnitContractVerify         = "delivery_unit.contract.verify"
	CommandUnitGapReport              = "delivery_unit.gap.report"
	CommandUnitJourneyComplete        = "delivery_unit.journey.complete"
	CommandProductRevisionRecord      = "product_revision.record"
	CommandQualityRecord              = "quality.record"
	CommandAcceptanceEnvironmentReady = "acceptance.environment.ready"
	CommandAcceptanceBugReport        = "acceptance.bug.report"
	CommandAcceptanceBugTriage        = "acceptance.bug.triage"
	CommandAcceptanceBugFixReady      = "acceptance.bug.fix.ready"
	CommandAcceptanceBugResolve       = "acceptance.bug.resolve"
	CommandAcceptanceBugReopen        = "acceptance.bug.reopen"
	CommandAcceptanceConfirm          = "acceptance.confirm"
	CommandReleaseChecksReplace       = "release_checks.replace"
	CommandReleaseCheckRecord         = "release_check.record"
	CommandReleasePrepare             = "release.prepare"
	CommandReleaseReissue             = "release.reissue"
	CommandReleaseApprove             = "release.approve"
	CommandReleaseDeployResult        = "release.deploy_result"
	CommandReleaseReconcile           = "release.reconcile"
)

const (
	PermissionProductRead      = "delivery_product.read"
	PermissionProductWrite     = "delivery_product.write"
	PermissionDeliveryRunRead  = "delivery_run.read"
	PermissionDeliveryRunWrite = "delivery_run.write"
	PermissionDeploymentRecord = "delivery_deployment.record"
)

type ActorKind string

const (
	ActorHuman  ActorKind = "human"
	ActorAgent  ActorKind = "agent"
	ActorSystem ActorKind = "system"
)

type Actor struct {
	ID   string    `json:"id"`
	Kind ActorKind `json:"kind"`
}

type Session struct {
	WorkspaceID string   `json:"workspace_id"`
	Actor       Actor    `json:"actor"`
	Permissions []string `json:"permissions"`
}

type AvailableAction struct {
	Command   string    `json:"command"`
	TargetID  string    `json:"target_id,omitempty"`
	ActorKind ActorKind `json:"actor_kind"`
}

type Command struct {
	ClientID         string          `json:"client_id"`
	ExpectedRevision uint64          `json:"expected_revision"`
	Type             string          `json:"type"`
	Payload          json.RawMessage `json:"payload"`
}

func (command Command) Validate() error {
	if strings.TrimSpace(command.ClientID) == "" {
		return &Error{Class: ErrorClassBadRequest, Code: "client_id_required", Message: "Every write requires client_id."}
	}
	if _, err := DecodeCommandPayload(command.Type, command.Payload); err != nil {
		return err
	}
	return nil
}

type ErrorClass = apperror.ErrorKind

const (
	ErrorClassBadRequest  = apperror.KindBadRequest
	ErrorClassForbidden   = apperror.KindForbidden
	ErrorClassNotFound    = apperror.KindNotFound
	ErrorClassConflict    = apperror.KindConflict
	ErrorClassRateLimited = apperror.KindRateLimited
	ErrorClassUnavailable = apperror.KindUnavailable
	ErrorClassInternal    = apperror.KindInternal
)

type Error struct {
	Class   ErrorClass     `json:"-"`
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func (e *Error) ApplicationErrorKind() string {
	if e == nil {
		return ""
	}
	return string(apperror.NormalizeKind(string(e.Class)))
}

func (e *Error) ErrorCode() string {
	if e == nil {
		return ""
	}
	code := strings.TrimSpace(e.Code)
	if code == "" {
		return ""
	}
	if strings.Contains(code, ".") {
		return code
	}
	return "delivery." + code
}

func (*Error) ErrorParams() map[string]string { return nil }

type ApplicationRef struct {
	RuntimeID string `json:"runtime_id"`
}

func (reference ApplicationRef) Validate() error {
	if strings.TrimSpace(reference.RuntimeID) == "" {
		return fmt.Errorf("Delivery runtime identity is required")
	}
	return nil
}

type DeploymentMode string

const (
	DeploymentModeModule DeploymentMode = "module"
	DeploymentModeSaaS   DeploymentMode = "saas"
)

type Capabilities struct {
	ProductRead         bool `json:"product_read"`
	ProductCommand      bool `json:"product_command"`
	ConversationArchive bool `json:"conversation_archive"`
	FeatureAttachment   bool `json:"feature_attachment"`
	DeliveryRunRead     bool `json:"delivery_run_read"`
	DeliveryRunCommand  bool `json:"delivery_run_command"`
	AgentContext        bool `json:"agent_context"`
}

type Descriptor struct {
	ProtocolVersion  string         `json:"protocol_version"`
	Mode             DeploymentMode `json:"mode"`
	RuntimeID        string         `json:"runtime_id"`
	Capabilities     Capabilities   `json:"capabilities"`
	SupportedLocales []string       `json:"supported_locales"`
}

func (descriptor Descriptor) Validate() error {
	if descriptor.ProtocolVersion != ProtocolVersionV1 {
		return fmt.Errorf("unsupported Delivery protocol %q", descriptor.ProtocolVersion)
	}
	if descriptor.Mode != DeploymentModeModule && descriptor.Mode != DeploymentModeSaaS {
		return fmt.Errorf("invalid Delivery deployment mode %q", descriptor.Mode)
	}
	if strings.TrimSpace(descriptor.RuntimeID) == "" {
		return fmt.Errorf("Delivery descriptor runtime identity is required")
	}
	capabilities := descriptor.Capabilities
	if !capabilities.ProductRead || !capabilities.ProductCommand || !capabilities.ConversationArchive || !capabilities.FeatureAttachment || !capabilities.DeliveryRunRead || !capabilities.DeliveryRunCommand || !capabilities.AgentContext {
		return fmt.Errorf("Delivery descriptor is missing a required capability")
	}
	if len(descriptor.SupportedLocales) == 0 || descriptor.SupportedLocales[0] != "en" {
		return fmt.Errorf("Delivery descriptor must advertise English first")
	}
	return nil
}

type DeliveryStartResult struct {
	Product     ProductProjection     `json:"product"`
	DeliveryRun DeliveryRunProjection `json:"delivery_run"`
}

type DeliveryRunProjection = Projection
type DeliveryRunAgentContext = AgentContext

type Binding interface {
	Descriptor() Descriptor
	Session(context.Context, string) (Session, error)
	ListProducts(context.Context, string) ([]ProductProjection, error)
	GetProduct(context.Context, string, string) (ProductProjection, error)
	ProductAgentContext(context.Context, string, string) (ProductAgentContext, error)
	DispatchProduct(context.Context, string, string, Command) (ProductProjection, error)
	AppendFeatureMessage(context.Context, string, string, string, FeatureMessageAppend) (FeatureMessage, error)
	ListFeatureMessages(context.Context, string, string, string, string, int) (FeatureMessagesPage, error)
	UploadFeatureAttachment(context.Context, string, string, string, FeatureAttachmentUpload) (FeatureAttachment, error)
	ListFeatureAttachments(context.Context, string, string, string) ([]FeatureAttachment, error)
	DownloadFeatureAttachment(context.Context, string, string, string, string) (FeatureAttachmentDownload, error)
	RemoveFeatureAttachment(context.Context, string, string, string, string, FeatureAttachmentRemove) (FeatureAttachment, error)
	UploadAcceptanceAttachment(context.Context, string, string, AcceptanceAttachmentUpload) (AcceptanceAttachment, error)
	DownloadAcceptanceAttachment(context.Context, string, string, string) (AcceptanceAttachmentDownload, error)
	RemoveAcceptanceAttachment(context.Context, string, string, string, AcceptanceAttachmentRemove) (AcceptanceAttachment, error)
	StartDelivery(context.Context, string, string, string, Command) (DeliveryStartResult, error)
	ListDeliveryRuns(context.Context, string, string) ([]DeliveryRunProjection, error)
	GetDeliveryRun(context.Context, string, string) (DeliveryRunProjection, error)
	DeliveryRunAgentContext(context.Context, string, string) (DeliveryRunAgentContext, error)
	DispatchDeliveryRun(context.Context, string, string, Command) (DeliveryRunProjection, error)
	Close(context.Context) error
}
