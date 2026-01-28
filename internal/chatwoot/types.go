package chatwoot

// WebhookEvent represents a Chatwoot webhook payload
type WebhookEvent struct {
	Event        string       `json:"event"`
	ID           int          `json:"id"`
	Content      string       `json:"content"`
	MessageType  interface{}  `json:"message_type"` // can be string or int (0=incoming, 1=outgoing)
	ContentType  string       `json:"content_type"` // text, input_select, etc.
	Private      bool         `json:"private"`
	Conversation Conversation `json:"conversation"`
	Sender       Contact      `json:"sender"`
	Account      Account      `json:"account"`
	Inbox        Inbox        `json:"inbox"`
}

// IsIncoming returns true if the message is from a contact (incoming)
func (e *WebhookEvent) IsIncoming() bool {
	switch v := e.MessageType.(type) {
	case string:
		return v == "incoming"
	case float64:
		return int(v) == 0
	case int:
		return v == 0
	}
	return false
}

type Conversation struct {
	ID                    int                    `json:"id"`
	AccountID             int                    `json:"account_id"`
	InboxID               int                    `json:"inbox_id"`
	Status                string                 `json:"status"` // open, resolved, pending
	AssigneeID            int                    `json:"assignee_id"`
	TeamID                int                    `json:"team_id"`
	ContactInbox          ContactInbox           `json:"contact_inbox"`
	Messages              []Message              `json:"messages"`
	Meta                  ConversationMeta       `json:"meta"`
	CustomAttributes      map[string]interface{} `json:"custom_attributes"`
	AdditionalAttributes  map[string]interface{} `json:"additional_attributes"`
}

type ConversationMeta struct {
	Sender   Contact `json:"sender"`
	Assignee *Agent  `json:"assignee"`
	Team     *Team   `json:"team"`
}

type Contact struct {
	ID               int                    `json:"id"`
	Name             string                 `json:"name"`
	Email            string                 `json:"email"`
	Phone            string                 `json:"phone_number"`
	Thumbnail        string                 `json:"thumbnail"`
	CustomAttributes map[string]interface{} `json:"custom_attributes"`
}

type ContactInbox struct {
	ID        int    `json:"id"`
	ContactID int    `json:"contact_id"`
	InboxID   int    `json:"inbox_id"`
	SourceID  string `json:"source_id"`
}

type Agent struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Available bool   `json:"available"`
}

type Team struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Account struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Inbox struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Message struct {
	ID           int                    `json:"id"`
	Content      string                 `json:"content"`
	MessageType  interface{}            `json:"message_type"` // can be string or int
	ContentType  string                 `json:"content_type"`
	Private      bool                   `json:"private"`
	SenderID     int                    `json:"sender_id"`
	SenderType   string                 `json:"sender_type"` // Contact, User
	CreatedAt    int64                  `json:"created_at"`
	Attachments  []Attachment           `json:"attachments"`
}

type Attachment struct {
	ID          int    `json:"id"`
	FileType    string `json:"file_type"`
	AccountID   int    `json:"account_id"`
	Extension   string `json:"extension"`
	DataURL     string `json:"data_url"`
	ThumbURL    string `json:"thumb_url"`
}
