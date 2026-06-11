package sendcore

import "time"

type SendEmailParams struct {
	From       string            `json:"from"`
	To         []string          `json:"to"`
	Subject    string            `json:"subject"`
	Html       string            `json:"html,omitempty"`
	Text       string            `json:"text,omitempty"`
	Cc         []string          `json:"cc,omitempty"`
	Bcc        []string          `json:"bcc,omitempty"`
	ReplyTo    string            `json:"replyTo,omitempty"`
	Attachments []Attachment     `json:"attachments,omitempty"`
	Tags       map[string]string `json:"tags,omitempty"`
	Headers    map[string]string `json:"headers,omitempty"`
	TrackOpens bool              `json:"trackOpens,omitempty"`
	TrackClicks bool             `json:"trackClicks,omitempty"`
}

type Attachment struct {
	Filename string `json:"filename"`
	Content  string `json:"content"`
	Type     string `json:"type,omitempty"`
}

type SendEmailResponse struct {
	Id     string `json:"id"`
	Status string `json:"status"`
}

type Domain struct {
	Id                string     `json:"id"`
	Name              string     `json:"name"`
	Status            string     `json:"status"`
	SpfStatus         string     `json:"spfStatus"`
	DkimStatus        string     `json:"dkimStatus"`
	DmarcStatus       string     `json:"dmarcStatus"`
	VerificationToken string     `json:"verificationToken"`
	CreatedAt         time.Time  `json:"createdAt"`
	UpdatedAt         time.Time  `json:"updatedAt"`
}

type DnsRecord struct {
	Type     string `json:"type"`
	Name     string `json:"name"`
	Value    string `json:"value"`
	Priority int    `json:"priority,omitempty"`
}

type Broadcast struct {
	Id          string                 `json:"id"`
	Name        string                 `json:"name"`
	Subject     string                 `json:"subject"`
	From        string                 `json:"from"`
	Html        string                 `json:"html"`
	ListId      string                 `json:"listId"`
	Status      string                 `json:"status"`
	ScheduledAt *time.Time             `json:"scheduledAt,omitempty"`
	SentCount   int                    `json:"sentCount"`
	OpenedCount int                    `json:"openedCount"`
	ClickedCount int                   `json:"clickedCount"`
	CreatedAt   time.Time              `json:"createdAt"`
	UpdatedAt   time.Time              `json:"updatedAt"`
}

type AudienceList struct {
	Id          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	ContactCount int      `json:"contactCount"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type EmailTemplate struct {
	Id        string    `json:"id"`
	Name      string    `json:"name"`
	Subject   string    `json:"subject"`
	Html      string    `json:"html"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Suppression struct {
	Id        string    `json:"id"`
	Email     string    `json:"email"`
	Reason    string    `json:"reason,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type ApiKey struct {
	Id        string    `json:"id"`
	Name      string    `json:"name"`
	Prefix    string    `json:"prefix"`
	LastUsed  *time.Time `json:"lastUsed,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type CreateApiKeyResponse struct {
	Id        string    `json:"id"`
	Name      string    `json:"name"`
	Prefix    string    `json:"prefix"`
	Key       string    `json:"key"`
	CreatedAt time.Time `json:"createdAt"`
}

type AddContactParams struct {
	Email    string            `json:"email"`
	ListId   string            `json:"listId"`
	Name     string            `json:"name,omitempty"`
	Fields   map[string]string `json:"fields,omitempty"`
}

type VerifyEmailParams struct {
	Email string `json:"email"`
}

type VerifyEmailResponse struct {
	Email    string  `json:"email"`
	Valid    bool    `json:"valid"`
	Score    float64 `json:"score,omitempty"`
	Reason   string  `json:"reason,omitempty"`
}

type BatchVerifyParams struct {
	Emails []string `json:"emails"`
}

type BatchVerifyResponse struct {
	Results []VerifyEmailResponse `json:"results"`
}

type EmailLog struct {
	Id        string            `json:"id"`
	From      string            `json:"from"`
	To        []string          `json:"to"`
	Subject   string            `json:"subject"`
	Status    string            `json:"status"`
	Opens     int               `json:"opens"`
	Clicks    int               `json:"clicks"`
	Tags      map[string]string `json:"tags,omitempty"`
	CreatedAt time.Time         `json:"createdAt"`
}

type EmailStats struct {
	TotalSent     int `json:"totalSent"`
	TotalOpens    int `json:"totalOpens"`
	TotalClicks   int `json:"totalClicks"`
	TotalBounces  int `json:"totalBounces"`
	TotalComplaints int `json:"totalComplaints"`
}

type EmailAnalytics struct {
	Date   string `json:"date"`
	Sent   int    `json:"sent"`
	Opens  int    `json:"opens"`
	Clicks int    `json:"clicks"`
}

type Workflow struct {
	Id          string    `json:"id"`
	Name        string    `json:"name"`
	Status      string    `json:"status"`
	ListId      string    `json:"listId"`
	TriggerType string    `json:"triggerType"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type WorkflowStep struct {
	Id         string              `json:"id"`
	WorkflowId string              `json:"workflowId"`
	Type       string              `json:"type"`
	Order      int                 `json:"order"`
	Config     WorkflowStepConfig  `json:"config"`
	CreatedAt  time.Time           `json:"createdAt"`
}

type WorkflowStepConfig struct {
	TemplateId    string            `json:"templateId,omitempty"`
	From          string            `json:"from,omitempty"`
	Subject       string            `json:"subject,omitempty"`
	DelayDays     int               `json:"delayDays,omitempty"`
	DelayHours    int               `json:"delayHours,omitempty"`
	Condition     string            `json:"condition,omitempty"`
	WebhookUrl    string            `json:"webhookUrl,omitempty"`
	Headers       map[string]string `json:"headers,omitempty"`
}

type WorkflowExecution struct {
	Id         string     `json:"id"`
	WorkflowId string     `json:"workflowId"`
	ContactId  string     `json:"contactId"`
	Status     string     `json:"status"`
	CurrentStep int       `json:"currentStep"`
	StartedAt  time.Time  `json:"startedAt"`
	CompletedAt *time.Time `json:"completedAt,omitempty"`
}

type WorkflowExecutionLog struct {
	Id          string    `json:"id"`
	ExecutionId string    `json:"executionId"`
	StepId      string    `json:"stepId"`
	Action      string    `json:"action"`
	Status      string    `json:"status"`
	Message     string    `json:"message,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
}

type Webhook struct {
	Id        string    `json:"id"`
	Url       string    `json:"url"`
	Events    []string  `json:"events"`
	Secret    string    `json:"secret,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type SubscribeParams struct {
	Email  string `json:"email"`
	ListId string `json:"listId"`
	Name   string `json:"name,omitempty"`
}

type UnsubscribeParams struct {
	Email  string `json:"email"`
	ListId string `json:"listId"`
}

type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	Total      int         `json:"total"`
	TotalPages int         `json:"totalPages"`
}

type SuppressionListParams struct {
	Page   int    `json:"page,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	Search string `json:"search,omitempty"`
}

type AddSuppressionParams struct {
	Email  string `json:"email"`
	Reason string `json:"reason,omitempty"`
}

// ─── Agent Inbox Types ──────────────────────────

type AgentInbox struct {
	Id           string            `json:"id"`
	EmailAddress string            `json:"emailAddress"`
	DisplayName  string            `json:"displayName,omitempty"`
	WebhookUrl   string            `json:"webhookUrl,omitempty"`
	Status       string            `json:"status"`
	Metadata     map[string]any    `json:"metadata,omitempty"`
	CreatedAt    string            `json:"createdAt"`
	UpdatedAt    string            `json:"updatedAt"`
}

type CreateAgentInboxParams struct {
	DisplayName string         `json:"displayName,omitempty"`
	WebhookUrl  string         `json:"webhookUrl,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	DomainId    string         `json:"domainId,omitempty"`
	LocalPrefix string         `json:"localPrefix,omitempty"`
}

type InboundEmail struct {
	Id          string `json:"id"`
	InboxId     string `json:"inboxId"`
	FromAddress string `json:"fromAddress"`
	FromName    string `json:"fromName,omitempty"`
	ToAddress   string `json:"toAddress"`
	Subject     string `json:"subject,omitempty"`
	BodyText    string `json:"bodyText,omitempty"`
	BodyHtml    string `json:"bodyHtml,omitempty"`
	ParsedOtp   string `json:"parsedOtp,omitempty"`
	MessageId   string `json:"messageId,omitempty"`
	InReplyTo   string `json:"inReplyTo,omitempty"`
	References  string `json:"references,omitempty"`
	IsRead      bool   `json:"isRead"`
	ReceivedAt  string `json:"receivedAt"`
}

type InboundAttachment struct {
	Id       string `json:"id"`
	EmailId  string `json:"emailId"`
	Filename string `json:"filename"`
	MimeType string `json:"mimeType"`
	Size     int    `json:"size"`
}

type InboundThread struct {
	Id             string `json:"id"`
	InboxId        string `json:"inboxId"`
	Subject        string `json:"subject,omitempty"`
	EmailCount     int    `json:"emailCount"`
	LastSnippet    string `json:"lastSnippet,omitempty"`
	LastActivityAt string `json:"lastActivityAt"`
	IsRead         bool   `json:"isRead"`
}

type SendAsAgentParams struct {
	To        []string `json:"to"`
	Subject   string   `json:"subject"`
	Body      string   `json:"body"`
	ThreadId  string   `json:"threadId,omitempty"`
}

type PaginatedThreads struct {
	Data       []InboundThread `json:"data"`
	Page       int             `json:"page"`
	Limit      int             `json:"limit"`
	Total      int             `json:"total"`
	TotalPages int             `json:"totalPages"`
}

type PaginatedEmails struct {
	Data       []InboundEmail `json:"data"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	Total      int            `json:"total"`
	TotalPages int            `json:"totalPages"`
}
