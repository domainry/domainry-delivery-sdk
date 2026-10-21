// Package remote provides the HTTP-backed Delivery SaaS Binding.
package remote

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	deliverysdk "github.com/domainry/domainry-delivery-sdk"
	"github.com/domainry/domainry-foundation/apperror"
	"github.com/domainry/domainry-foundation/httpresponse"
	"github.com/domainry/domainry-foundation/telemetry"
)

type Config struct {
	BaseURL   string
	RuntimeID string
	Client    *http.Client
}

type Binding struct {
	baseURL    string
	client     *http.Client
	descriptor deliverysdk.Descriptor
}

func Open(ctx context.Context, config Config) (*Binding, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(config.BaseURL), "/")
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("a valid Delivery SaaS base URL is required")
	}
	client := config.Client
	if client == nil {
		client = http.DefaultClient
	}
	binding := &Binding{baseURL: baseURL, client: telemetry.InstrumentHTTPClient(client, "github.com/domainry/domainry-delivery-sdk/remote")}
	if err := binding.doJSON(ctx, http.MethodGet, "/api/v1/delivery/descriptor", nil, &binding.descriptor); err != nil {
		return nil, err
	}
	if err := binding.descriptor.Validate(); err != nil {
		return nil, err
	}
	if binding.descriptor.Mode != deliverysdk.DeploymentModeSaaS {
		return nil, fmt.Errorf("remote Delivery endpoint did not advertise SaaS mode")
	}
	if strings.TrimSpace(config.RuntimeID) == "" || binding.descriptor.RuntimeID != strings.TrimSpace(config.RuntimeID) {
		return nil, fmt.Errorf("remote Delivery endpoint runtime identity does not match the requested audience")
	}
	return binding, nil
}

func (binding *Binding) Descriptor() deliverysdk.Descriptor { return binding.descriptor }

func (binding *Binding) Session(ctx context.Context, workspaceID string) (deliverysdk.Session, error) {
	var response deliverysdk.Session
	err := binding.doJSON(ctx, http.MethodGet, workspacePath(workspaceID)+"/session", nil, &response)
	return response, err
}

func (binding *Binding) ListProducts(ctx context.Context, workspaceID string) ([]deliverysdk.ProductProjection, error) {
	var response struct {
		Data []deliverysdk.ProductProjection `json:"data"`
	}
	err := binding.doJSON(ctx, http.MethodGet, workspacePath(workspaceID)+"/products", nil, &response)
	return response.Data, err
}

func (binding *Binding) GetProduct(ctx context.Context, workspaceID, productID string) (deliverysdk.ProductProjection, error) {
	var response deliverysdk.ProductProjection
	err := binding.doJSON(ctx, http.MethodGet, productPath(workspaceID, productID), nil, &response)
	return response, err
}

func (binding *Binding) ProductAgentContext(ctx context.Context, workspaceID, productID string) (deliverysdk.ProductAgentContext, error) {
	var response deliverysdk.ProductAgentContext
	err := binding.doJSON(ctx, http.MethodGet, productPath(workspaceID, productID)+"/agent-context", nil, &response)
	return response, err
}

func (binding *Binding) DispatchProduct(ctx context.Context, workspaceID, productID string, command deliverysdk.Command) (deliverysdk.ProductProjection, error) {
	var response deliverysdk.ProductProjection
	err := binding.doJSON(ctx, http.MethodPost, productPath(workspaceID, productID)+"/commands", command, &response)
	return response, err
}

func (binding *Binding) AppendFeatureMessage(ctx context.Context, workspaceID, productID, featureID string, input deliverysdk.FeatureMessageAppend) (deliverysdk.FeatureMessage, error) {
	var response deliverysdk.FeatureMessage
	err := binding.doJSON(ctx, http.MethodPost, featurePath(workspaceID, productID, featureID)+"/messages", input, &response)
	return response, err
}

func (binding *Binding) ListFeatureMessages(ctx context.Context, workspaceID, productID, featureID, cursor string, limit int) (deliverysdk.FeatureMessagesPage, error) {
	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	var response deliverysdk.FeatureMessagesPage
	err := binding.doJSON(ctx, http.MethodGet, featurePath(workspaceID, productID, featureID)+"/messages?"+query.Encode(), nil, &response)
	return response, err
}

func (binding *Binding) UploadFeatureAttachment(ctx context.Context, workspaceID, productID, featureID string, input deliverysdk.FeatureAttachmentUpload) (deliverysdk.FeatureAttachment, error) {
	var response deliverysdk.FeatureAttachment
	err := binding.doJSON(ctx, http.MethodPost, featurePath(workspaceID, productID, featureID)+"/attachments", input, &response)
	return response, err
}

func (binding *Binding) ListFeatureAttachments(ctx context.Context, workspaceID, productID, featureID string) ([]deliverysdk.FeatureAttachment, error) {
	var response struct {
		Data []deliverysdk.FeatureAttachment `json:"data"`
	}
	err := binding.doJSON(ctx, http.MethodGet, featurePath(workspaceID, productID, featureID)+"/attachments", nil, &response)
	return response.Data, err
}

func (binding *Binding) DownloadFeatureAttachment(ctx context.Context, workspaceID, productID, featureID, attachmentID string) (deliverysdk.FeatureAttachmentDownload, error) {
	var response deliverysdk.FeatureAttachmentDownload
	err := binding.doJSON(ctx, http.MethodGet, featurePath(workspaceID, productID, featureID)+"/attachments/"+url.PathEscape(attachmentID), nil, &response)
	return response, err
}

func (binding *Binding) RemoveFeatureAttachment(ctx context.Context, workspaceID, productID, featureID, attachmentID string, input deliverysdk.FeatureAttachmentRemove) (deliverysdk.FeatureAttachment, error) {
	var response deliverysdk.FeatureAttachment
	err := binding.doJSON(ctx, http.MethodDelete, featurePath(workspaceID, productID, featureID)+"/attachments/"+url.PathEscape(attachmentID), input, &response)
	return response, err
}

func (binding *Binding) UploadAcceptanceAttachment(ctx context.Context, workspaceID, deliveryRunID string, input deliverysdk.AcceptanceAttachmentUpload) (deliverysdk.AcceptanceAttachment, error) {
	var response deliverysdk.AcceptanceAttachment
	err := binding.doJSON(ctx, http.MethodPost, deliveryRunPath(workspaceID, deliveryRunID)+"/acceptance-attachments", input, &response)
	return response, err
}

func (binding *Binding) DownloadAcceptanceAttachment(ctx context.Context, workspaceID, deliveryRunID, attachmentID string) (deliverysdk.AcceptanceAttachmentDownload, error) {
	var response deliverysdk.AcceptanceAttachmentDownload
	err := binding.doJSON(ctx, http.MethodGet, deliveryRunPath(workspaceID, deliveryRunID)+"/acceptance-attachments/"+url.PathEscape(attachmentID), nil, &response)
	return response, err
}

func (binding *Binding) RemoveAcceptanceAttachment(ctx context.Context, workspaceID, deliveryRunID, attachmentID string, input deliverysdk.AcceptanceAttachmentRemove) (deliverysdk.AcceptanceAttachment, error) {
	var response deliverysdk.AcceptanceAttachment
	err := binding.doJSON(ctx, http.MethodDelete, deliveryRunPath(workspaceID, deliveryRunID)+"/acceptance-attachments/"+url.PathEscape(attachmentID), input, &response)
	return response, err
}

func (binding *Binding) StartDelivery(ctx context.Context, workspaceID, productID, deliveryRunID string, command deliverysdk.Command) (deliverysdk.DeliveryStartResult, error) {
	var response deliverysdk.DeliveryStartResult
	path := productPath(workspaceID, productID) + "/delivery-runs/" + url.PathEscape(deliveryRunID)
	err := binding.doJSON(ctx, http.MethodPost, path, command, &response)
	return response, err
}

func (binding *Binding) ListDeliveryRuns(ctx context.Context, workspaceID, productID string) ([]deliverysdk.DeliveryRunProjection, error) {
	path := workspacePath(workspaceID) + "/delivery-runs"
	if strings.TrimSpace(productID) != "" {
		path += "?product_id=" + url.QueryEscape(productID)
	}
	var response struct {
		Data []deliverysdk.DeliveryRunProjection `json:"data"`
	}
	err := binding.doJSON(ctx, http.MethodGet, path, nil, &response)
	return response.Data, err
}

func (binding *Binding) GetDeliveryRun(ctx context.Context, workspaceID, deliveryRunID string) (deliverysdk.DeliveryRunProjection, error) {
	var response deliverysdk.DeliveryRunProjection
	err := binding.doJSON(ctx, http.MethodGet, deliveryRunPath(workspaceID, deliveryRunID), nil, &response)
	return response, err
}

func (binding *Binding) DeliveryRunAgentContext(ctx context.Context, workspaceID, deliveryRunID string) (deliverysdk.DeliveryRunAgentContext, error) {
	var response deliverysdk.DeliveryRunAgentContext
	err := binding.doJSON(ctx, http.MethodGet, deliveryRunPath(workspaceID, deliveryRunID)+"/agent-context", nil, &response)
	return response, err
}

func (binding *Binding) DispatchDeliveryRun(ctx context.Context, workspaceID, deliveryRunID string, command deliverysdk.Command) (deliverysdk.DeliveryRunProjection, error) {
	var response deliverysdk.DeliveryRunProjection
	err := binding.doJSON(ctx, http.MethodPost, deliveryRunPath(workspaceID, deliveryRunID)+"/commands", command, &response)
	return response, err
}

func (binding *Binding) Close(context.Context) error { return nil }

func (binding *Binding) doJSON(ctx context.Context, method, path string, input, output any) error {
	var body io.Reader
	if input != nil {
		encoded, err := json.Marshal(input)
		if err != nil {
			return err
		}
		body = bytes.NewReader(encoded)
	}
	ctx = telemetry.WithHTTPClientOperation(ctx, "delivery.remote")
	request, err := http.NewRequestWithContext(ctx, method, binding.baseURL+path, body)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Accept-Language", deliverysdk.LocaleFromContext(ctx))
	if input != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if token, ok := deliverysdk.AccessTokenFromContext(ctx); ok {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	return binding.do(request, output)
}

func (binding *Binding) do(request *http.Request, output any) error {
	response, err := binding.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(response.Body, 8<<20))
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return decodeErrorWithDecoder(response.StatusCode, decoder)
	}
	if output == nil || response.StatusCode == http.StatusNoContent {
		return nil
	}
	if err := decoder.Decode(output); err != nil {
		return &deliverysdk.Error{Class: deliverysdk.ErrorClassUnavailable, Code: "remote_response_invalid", Message: "Delivery SaaS returned an invalid response."}
	}
	return nil
}

func decodeErrorWithDecoder(statusCode int, decoder *json.Decoder) error {
	var response httpresponse.ErrorResponse
	if err := decoder.Decode(&response); err != nil || strings.TrimSpace(response.Code) == "" {
		return &deliverysdk.Error{Class: deliveryErrorClassForHTTPStatus(statusCode), Code: "remote_failure", Message: fmt.Sprintf("Delivery SaaS returned HTTP %d.", statusCode)}
	}
	code := strings.TrimPrefix(strings.TrimSpace(response.Code), "delivery.")
	details := make(map[string]any, len(response.Params))
	for key, value := range response.Params {
		details[key] = value
	}
	return &deliverysdk.Error{Class: deliveryErrorClassForHTTPStatus(statusCode), Code: code, Message: response.Message, Details: details}
}

func deliveryErrorClassForHTTPStatus(status int) deliverysdk.ErrorClass {
	switch status {
	case http.StatusBadRequest, http.StatusRequestEntityTooLarge, http.StatusUnprocessableEntity:
		return apperror.KindBadRequest
	case http.StatusUnauthorized, http.StatusForbidden:
		return apperror.KindForbidden
	case http.StatusNotFound:
		return apperror.KindNotFound
	case http.StatusConflict, http.StatusPreconditionFailed:
		return apperror.KindConflict
	case http.StatusTooManyRequests:
		return apperror.KindRateLimited
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return apperror.KindUnavailable
	default:
		return apperror.KindInternal
	}
}

func workspacePath(workspaceID string) string {
	return "/api/v1/workspaces/" + url.PathEscape(workspaceID)
}

func productPath(workspaceID, productID string) string {
	return workspacePath(workspaceID) + "/products/" + url.PathEscape(productID)
}

func deliveryRunPath(workspaceID, deliveryRunID string) string {
	return workspacePath(workspaceID) + "/delivery-runs/" + url.PathEscape(deliveryRunID)
}

func featurePath(workspaceID, productID, featureID string) string {
	return productPath(workspaceID, productID) + "/features/" + url.PathEscape(featureID)
}

var _ deliverysdk.Binding = (*Binding)(nil)
