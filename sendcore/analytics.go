package sendcore

import "encoding/json"

type AnalyticsResource struct {
	client *Client
}

func (r *AnalyticsResource) Get(days int) ([]EmailAnalytics, error) {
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

func (r *AnalyticsResource) Stats() (*EmailStats, error) {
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
