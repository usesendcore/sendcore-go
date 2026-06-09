package sendcore

import "encoding/json"

type ContactsResource struct {
	client *Client
}

func (r *ContactsResource) Subscribe(params SubscribeParams) error {
	_, err := r.client.do("POST", "/organizations/audience/subscribe", params)
	return err
}

func (r *ContactsResource) Unsubscribe(params UnsubscribeParams) error {
	_, err := r.client.do("POST", "/organizations/audience/unsubscribe", params)
	return err
}
