package sendcore

import "encoding/json"

type TemplatesResource struct {
	client *Client
}

func (r *TemplatesResource) List() ([]EmailTemplate, error) {
	b, err := r.client.do("GET", "/organizations/templates", nil)
	if err != nil {
		return nil, err
	}
	var templates []EmailTemplate
	if err := json.Unmarshal(b, &templates); err != nil {
		return nil, err
	}
	return templates, nil
}

func (r *TemplatesResource) Get(id string) (*EmailTemplate, error) {
	b, err := r.client.do("GET", "/organizations/templates/"+id, nil)
	if err != nil {
		return nil, err
	}
	var tmpl EmailTemplate
	if err := json.Unmarshal(b, &tmpl); err != nil {
		return nil, err
	}
	return &tmpl, nil
}

func (r *TemplatesResource) Create(params EmailTemplate) (*EmailTemplate, error) {
	b, err := r.client.do("POST", "/organizations/templates", params)
	if err != nil {
		return nil, err
	}
	var tmpl EmailTemplate
	if err := json.Unmarshal(b, &tmpl); err != nil {
		return nil, err
	}
	return &tmpl, nil
}

func (r *TemplatesResource) Update(id string, params EmailTemplate) (*EmailTemplate, error) {
	b, err := r.client.do("PUT", "/organizations/templates/"+id, params)
	if err != nil {
		return nil, err
	}
	var tmpl EmailTemplate
	if err := json.Unmarshal(b, &tmpl); err != nil {
		return nil, err
	}
	return &tmpl, nil
}

func (r *TemplatesResource) Delete(id string) error {
	_, err := r.client.do("DELETE", "/organizations/templates/"+id, nil)
	return err
}
