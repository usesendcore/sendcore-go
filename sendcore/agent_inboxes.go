package sendcore

import "encoding/json"

type AgentInboxesResource struct {
	client *Client
}

func (r *AgentInboxesResource) Create(params CreateAgentInboxParams) (*AgentInbox, error) {
	b, err := r.client.do("POST", "/agent-inboxes", params)
	if err != nil {
		return nil, err
	}
	var inbox AgentInbox
	if err := json.Unmarshal(b, &inbox); err != nil {
		return nil, err
	}
	return &inbox, nil
}

func (r *AgentInboxesResource) List() ([]AgentInbox, error) {
	b, err := r.client.do("GET", "/agent-inboxes", nil)
	if err != nil {
		return nil, err
	}
	var inboxes []AgentInbox
	if err := json.Unmarshal(b, &inboxes); err != nil {
		return nil, err
	}
	return inboxes, nil
}

func (r *AgentInboxesResource) Get(id string) (*AgentInbox, error) {
	b, err := r.client.do("GET", "/agent-inboxes/"+id, nil)
	if err != nil {
		return nil, err
	}
	var inbox AgentInbox
	if err := json.Unmarshal(b, &inbox); err != nil {
		return nil, err
	}
	return &inbox, nil
}

func (r *AgentInboxesResource) Delete(id string) error {
	_, err := r.client.do("DELETE", "/agent-inboxes/"+id, nil)
	return err
}

func (r *AgentInboxesResource) SetWebhook(id, url string) (*AgentInbox, error) {
	body := map[string]string{"url": url}
	b, err := r.client.do("PUT", "/agent-inboxes/"+id+"/webhook", body)
	if err != nil {
		return nil, err
	}
	var inbox AgentInbox
	if err := json.Unmarshal(b, &inbox); err != nil {
		return nil, err
	}
	return &inbox, nil
}

func (r *AgentInboxesResource) GetEmails(id string, page, limit int, search string) (*PaginatedEmails, error) {
	path := "/agent-inboxes/" + id + "/emails"
	qs := ""
	if page > 0 || limit > 0 || search != "" {
		qs += "?"
		first := true
		if page > 0 {
			qs += "page=" + itoa(page)
			first = false
		}
		if limit > 0 {
			if !first {
				qs += "&"
			}
			qs += "limit=" + itoa(limit)
			first = false
		}
		if search != "" {
			if !first {
				qs += "&"
			}
			qs += "search=" + search
		}
	}
	b, err := r.client.do("GET", path+qs, nil)
	if err != nil {
		return nil, err
	}
	var result PaginatedEmails
	if err := json.Unmarshal(b, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *AgentInboxesResource) GetEmail(inboxId, emailId string) (*InboundEmail, error) {
	b, err := r.client.do("GET", "/agent-inboxes/"+inboxId+"/emails/"+emailId, nil)
	if err != nil {
		return nil, err
	}
	var email InboundEmail
	if err := json.Unmarshal(b, &email); err != nil {
		return nil, err
	}
	return &email, nil
}

func (r *AgentInboxesResource) MarkAsRead(inboxId, emailId string) error {
	_, err := r.client.do("PUT", "/agent-inboxes/"+inboxId+"/emails/"+emailId+"/read", nil)
	return err
}

func (r *AgentInboxesResource) SendEmail(id string, params SendAsAgentParams) (map[string]any, error) {
	b, err := r.client.do("POST", "/agent-inboxes/"+id+"/send", params)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(b, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *AgentInboxesResource) ListThreads(inboxId string, page, limit int) (*PaginatedThreads, error) {
	path := "/agent-inboxes/" + inboxId + "/threads"
	qs := ""
	if page > 0 || limit > 0 {
		qs += "?"
		first := true
		if page > 0 {
			qs += "page=" + itoa(page)
			first = false
		}
		if limit > 0 {
			if !first {
				qs += "&"
			}
			qs += "limit=" + itoa(limit)
		}
	}
	b, err := r.client.do("GET", path+qs, nil)
	if err != nil {
		return nil, err
	}
	var result PaginatedThreads
	if err := json.Unmarshal(b, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *AgentInboxesResource) GetThread(inboxId, threadId string) (map[string]any, error) {
	b, err := r.client.do("GET", "/agent-inboxes/"+inboxId+"/threads/"+threadId, nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(b, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *AgentInboxesResource) GetThreadByEmail(inboxId, emailId string) (map[string]any, error) {
	b, err := r.client.do("GET", "/agent-inboxes/"+inboxId+"/emails/"+emailId+"/thread", nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(b, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *AgentInboxesResource) GetAttachment(inboxId, emailId, attachmentId string) (map[string]any, error) {
	b, err := r.client.do("GET", "/agent-inboxes/"+inboxId+"/emails/"+emailId+"/attachments/"+attachmentId, nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(b, &result); err != nil {
		return nil, err
	}
	return result, nil
}
