package sendcore

import "encoding/json"

type SuppressionsResource struct {
	client *Client
}

func (r *SuppressionsResource) List(params SuppressionListParams) ([]Suppression, error) {
	path := "/organizations/suppressions"
	q := ""
	if params.Page > 0 {
		q += "&page=" + itoa(params.Page)
	}
	if params.Limit > 0 {
		q += "&limit=" + itoa(params.Limit)
	}
	if params.Search != "" {
		q += "&search=" + params.Search
	}
	if q != "" {
		path += "?" + q[1:]
	}
	b, err := r.client.do("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var suppressions []Suppression
	if err := json.Unmarshal(b, &suppressions); err != nil {
		return nil, err
	}
	return suppressions, nil
}

func (r *SuppressionsResource) Add(params AddSuppressionParams) (*Suppression, error) {
	b, err := r.client.do("POST", "/organizations/suppressions", params)
	if err != nil {
		return nil, err
	}
	var suppression Suppression
	if err := json.Unmarshal(b, &suppression); err != nil {
		return nil, err
	}
	return &suppression, nil
}

func (r *SuppressionsResource) Remove(id string) error {
	_, err := r.client.do("DELETE", "/organizations/suppressions/"+id, nil)
	return err
}
