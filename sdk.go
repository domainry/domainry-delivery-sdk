// Package deliverysdk defines the deployment-neutral Delivery boundary.
package deliverysdk

import (
	"context"
	"strings"

	"github.com/domainry/domainry-delivery-sdk/contract"
	"github.com/domainry/domainry-delivery-sdk/modulehost"
)

type ApplicationRef = contract.ApplicationRef
type Descriptor = contract.Descriptor
type DeploymentMode = contract.DeploymentMode
type Binding = contract.Binding
type Error = contract.Error
type ErrorClass = contract.ErrorClass
type Command = contract.Command
type Actor = contract.Actor
type ActorKind = contract.ActorKind
type Session = contract.Session
type ProductProjection = contract.ProductProjection
type ProductAgentContext = contract.ProductAgentContext
type FeatureMessage = contract.FeatureMessage
type FeatureMessageAppend = contract.FeatureMessageAppend
type FeatureMessagesPage = contract.FeatureMessagesPage
type FeatureAttachment = contract.FeatureAttachment
type FeatureAttachmentUpload = contract.FeatureAttachmentUpload
type FeatureAttachmentRemove = contract.FeatureAttachmentRemove
type FeatureAttachmentDownload = contract.FeatureAttachmentDownload
type AcceptanceAttachment = contract.AcceptanceAttachment
type AcceptanceAttachmentUpload = contract.AcceptanceAttachmentUpload
type AcceptanceAttachmentRemove = contract.AcceptanceAttachmentRemove
type AcceptanceAttachmentDownload = contract.AcceptanceAttachmentDownload
type DeliveryRunProjection = contract.DeliveryRunProjection
type DeliveryRunAgentContext = contract.DeliveryRunAgentContext
type DeliveryStartResult = contract.DeliveryStartResult
type Capabilities = contract.Capabilities

const (
	ProtocolVersionV1          = contract.ProtocolVersionV1
	DeploymentModeModule       = contract.DeploymentModeModule
	DeploymentModeSaaS         = contract.DeploymentModeSaaS
	ActorHuman                 = contract.ActorHuman
	ActorAgent                 = contract.ActorAgent
	ActorSystem                = contract.ActorSystem
	PermissionProductRead      = contract.PermissionProductRead
	PermissionProductWrite     = contract.PermissionProductWrite
	PermissionDeliveryRunRead  = contract.PermissionDeliveryRunRead
	PermissionDeliveryRunWrite = contract.PermissionDeliveryRunWrite
	PermissionDeploymentRecord = contract.PermissionDeploymentRecord
	ErrorClassBadRequest       = contract.ErrorClassBadRequest
	ErrorClassForbidden        = contract.ErrorClassForbidden
	ErrorClassNotFound         = contract.ErrorClassNotFound
	ErrorClassConflict         = contract.ErrorClassConflict
	ErrorClassRateLimited      = contract.ErrorClassRateLimited
	ErrorClassUnavailable      = contract.ErrorClassUnavailable
	ErrorClassInternal         = contract.ErrorClassInternal
)

const MaxFeatureAttachmentBytes = contract.MaxFeatureAttachmentBytes

func NewDescriptor(mode DeploymentMode, runtimeID string, locales []string) Descriptor {
	return Descriptor{
		ProtocolVersion: ProtocolVersionV1,
		Mode:            mode,
		RuntimeID:       strings.TrimSpace(runtimeID),
		Capabilities: Capabilities{
			ProductRead: true, ProductCommand: true,
			ConversationArchive: true, FeatureAttachment: true,
			DeliveryRunRead: true, DeliveryRunCommand: true, AgentContext: true,
		},
		SupportedLocales: append([]string(nil), locales...),
	}
}

type Factory interface {
	OpenModule(context.Context, ApplicationRef, modulehost.Host) (Binding, error)
}

type accessTokenContextKey struct{}
type localeContextKey struct{}

func WithAccessToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, accessTokenContextKey{}, strings.TrimSpace(token))
}

func AccessTokenFromContext(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	token, ok := ctx.Value(accessTokenContextKey{}).(string)
	return token, ok && strings.TrimSpace(token) != ""
}

func WithLocale(ctx context.Context, locale string) context.Context {
	return context.WithValue(ctx, localeContextKey{}, normalizeLocale(locale))
}

func LocaleFromContext(ctx context.Context) string {
	if ctx == nil {
		return "en"
	}
	locale, _ := ctx.Value(localeContextKey{}).(string)
	return normalizeLocale(locale)
}

func normalizeLocale(value string) string {
	value = strings.ToLower(strings.TrimSpace(strings.SplitN(value, ",", 2)[0]))
	value = strings.ReplaceAll(value, "_", "-")
	if strings.HasPrefix(value, "zh-hant") || value == "zh-tw" || value == "zh-hk" || value == "zh-mo" {
		return "zh-hant"
	}
	language := strings.SplitN(value, "-", 2)[0]
	for _, supported := range []string{"en", "zh", "ja", "ko", "es", "pt", "fr", "de", "it", "tr", "ar"} {
		if language == supported {
			return language
		}
	}
	return "en"
}
