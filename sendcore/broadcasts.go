package sendcore

import "encoding/json"

type BroadcastsResource struct {
	client *Client
}

func (r *BroadcastsResource) List() ([]Broadcast, error) {
	b, err := r.client.do("GET", "/organizations/broadcasts", nil)
	if err != nil {
		return nil, err
	}
	var broadcasts []Broadcast
	if err := json.Unmarshal(b, &broadcasts); err != nil {
		return nil, err
	}
	return broadcasts, nil
}

func (r *BroadcastsResource) Get(id string) (*Broadcast, error) {
	b, err := r.client.do("GET", "/organizations/broadcasts/"+id, nil)
	if err != nil {
		return nil, err
	}
	var broadcast Broadcast
	if err := json.Unmarshal(b, &broadcast); err != nil {
		return nil, err
	}
	return &broadcast, nil
}

func (r *BroadcastsResource) Create(params Broadcast) (*Broadcast, error) {
	b, err := r.client.do("POST", "/organizations/broadcasts", params)
	if err != nil {
		return nil, err
	}
	var broadcast Broadcast
	if err := json.Unmarshal(b, &broadcast); err != nil {
		return nil, err
	}
	return &broadcast, nil
}

func (r *BroadcastsResource) Update(id string, params Broadcast) (*Broadcast, error) {
	b, err := r.client.do("PUT", "/organizations/broadcasts/"+id, params)
	if err != nil {
		return nil, err
	}
	var broadcast Broadcast
	if err := json.Unmarshal(b, &broadcast); err != nil {
		return nil, err
	}
	return &broadcast, nil
}

func (r *BroadcastsResource) Delete(id string) error {
	_, err := r.client.do("DELETE", "/organizations/broadcasts/"+id, nil)
	return err
}

func (r *BroadcastsResource) Send(id string) (*Broadcast, error) {
	b, err := r.client.do("POST", "/organizations/broadcasts/"+id+"/send", nil)
	if err != nil {
		return nil, err
	}
	var broadcast Broadcast
	if err := json.Unmarshal(b, &broadcast); err != nil {
		return nil, err
	}
	return &broadcast, nil
}

func (r *BroadcastsResource) Schedule(id string, params map[string]interface{}) (*Broadcast, error) {
	b, err := r.client.do("POST", "/organizations/broadcasts/"+id+"/schedule", params)
	if err != nil {
		return nil, err
	}
	var broadcast Broadcast
	if err := json.Unmarshal(b, &broadcast); err != nil {
		return nil, err
	}
	return &broadcast, nil
}
