package sendcore

import (
	"encoding/json"
)

type EmailsResource struct {
	client *Client
}

func (r *EmailsResource) Send(params SendEmailParams) (*SendEmailResponse, error) {
	b, err := r.client.do("POST", "/emails/send", params)
	if err != nil {
		return nil, err
	}
	var resp SendEmailResponse
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (r *EmailsResource) Logs(page, limit int) ([]EmailLog, error) {
	path := "/emails/logs"
	q := ""
	if page > 0 {
		q += "&page=" + itoa(page)
	}
	if limit > 0 {
		q += "&limit=" + itoa(limit)
	}
	if q != "" {
		path += "?" + q[1:]
	}
	b, err := r.client.do("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var logs []EmailLog
	if err := json.Unmarshal(b, &logs); err != nil {
		return nil, err
	}
	return logs, nil
}

func (r *EmailsResource) GetLog(id string) (*EmailLog, error) {
	b, err := r.client.do("GET", "/emails/logs/"+id, nil)
	if err != nil {
		return nil, err
	}
	var log EmailLog
	if err := json.Unmarshal(b, &log); err != nil {
		return nil, err
	}
	return &log, nil
}

func (r *EmailsResource) Stats() (*EmailStats, error) {
	b, err := r.client.do("GET", "/emails/stats", nil)
	if err != nil {
		return nil, err
	}
	var stats EmailStats
	if err := json.Unmarshal(b, &stats); err != nil {
		return nil, err
	}
	return &stats, nil
}

func (r *EmailsResource) Analytics(days int) ([]EmailAnalytics, error) {
	path := "/emails/analytics"
	if days > 0 {
		path += "?days=" + itoa(days)
	}
	b, err := r.client.do("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var analytics []EmailAnalytics
	if err := json.Unmarshal(b, &analytics); err != nil {
		return nil, err
	}
	return analytics, nil
}
