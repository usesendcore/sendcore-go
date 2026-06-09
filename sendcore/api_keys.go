package sendcore

import "encoding/json"

type APIKeysResource struct {
	client *Client
}

func (r *APIKeysResource) List() ([]ApiKey, error) {
	b, err := r.client.do("GET", "/organizations/api-keys", nil)
	if err != nil {
		return nil, err
	}
	var keys []ApiKey
	if err := json.Unmarshal(b, &keys); err != nil {
		return nil, err
	}
	return keys, nil
}

func (r *APIKeysResource) Create(params map[string]string) (*CreateApiKeyResponse, error) {
	b, err := r.client.do("POST", "/organizations/api-keys", params)
	if err != nil {
		return nil, err
	}
	var resp CreateApiKeyResponse
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (r *APIKeysResource) CreateMCP(name string) (*CreateApiKeyResponse, error) {
	params := map[string]string{"name": name}
	b, err := r.client.do("POST", "/organizations/api-keys/mcp", params)
	if err != nil {
		return nil, err
	}
	var resp CreateApiKeyResponse
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (r *APIKeysResource) Revoke(id string) error {
	_, err := r.client.do("DELETE", "/organizations/api-keys/"+id, nil)
	return err
}
