package contract

const MaxFeatureAttachmentBytes int64 = 5 << 20

// FeatureMessage preserves the original user or local PM reply for one Feature.
type FeatureMessage struct {
	ID             string   `json:"id"`
	ConversationID string   `json:"conversation_id"`
	TurnID         string   `json:"turn_id"`
	Role           string   `json:"role"`
	Text           string   `json:"text"`
	AttachmentIDs  []string `json:"attachment_ids"`
	SourceID       string   `json:"source_id"`
	CreatedBy      string   `json:"created_by"`
	DeviceID       string   `json:"device_id"`
	CreatedAt      int64    `json:"created_at"`
}

type FeatureMessageAppend struct {
	ClientID         string   `json:"client_id"`
	DeviceID         string   `json:"device_id"`
	ExpectedRevision uint64   `json:"expected_revision"`
	TurnID           string   `json:"turn_id"`
	Role             string   `json:"role"`
	Text             string   `json:"text"`
	AttachmentIDs    []string `json:"attachment_ids"`
}

type FeatureMessagesPage struct {
	ConversationID string           `json:"conversation_id"`
	Data           []FeatureMessage `json:"data"`
	NextCursor     string           `json:"next_cursor,omitempty"`
}

type FeatureAttachment struct {
	ID             string `json:"id"`
	Filename       string `json:"filename"`
	ContentType    string `json:"content_type"`
	Bytes          int64  `json:"bytes"`
	SHA256         string `json:"sha256"`
	ContentRef     string `json:"content_ref"`
	Active         bool   `json:"active"`
	Revision       uint64 `json:"revision"`
	CreatedBy      string `json:"created_by"`
	DeviceID       string `json:"device_id"`
	RemoveDeviceID string `json:"remove_device_id,omitempty"`
	CreatedAt      int64  `json:"created_at"`
}

type FeatureAttachmentUpload struct {
	ClientID         string `json:"client_id"`
	DeviceID         string `json:"device_id"`
	ExpectedRevision uint64 `json:"expected_revision"`
	Filename         string `json:"filename"`
	Data             []byte `json:"data"`
}

type FeatureAttachmentRemove struct {
	ClientID         string `json:"client_id"`
	DeviceID         string `json:"device_id"`
	ExpectedRevision uint64 `json:"expected_revision"`
}

type FeatureAttachmentDownload struct {
	Attachment FeatureAttachment `json:"attachment"`
	Data       string            `json:"data"`
}

type AcceptanceAttachment = FeatureAttachment
type AcceptanceAttachmentUpload = FeatureAttachmentUpload
type AcceptanceAttachmentRemove = FeatureAttachmentRemove
type AcceptanceAttachmentDownload = FeatureAttachmentDownload
