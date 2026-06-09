package sendcore

import "encoding/json"

type AudienceListsResource struct {
	client *Client
}

func (r *AudienceListsResource) List() ([]AudienceList, error) {
	b, err := r.client.do("GET", "/organizations/audience/lists", nil)
	if err != nil {
		return nil, err
	}
	var lists []AudienceList
	if err := json.Unmarshal(b, &lists); err != nil {
		return nil, err
	}
	return lists, nil
}

func (r *AudienceListsResource) Create(params AudienceList) (*AudienceList, error) {
	b, err := r.client.do("POST", "/organizations/audience/lists", params)
	if err != nil {
		return nil, err
	}
	var list AudienceList
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, err
	}
	return &list, nil
}

func (r *AudienceListsResource) Update(id string, params AudienceList) (*AudienceList, error) {
	b, err := r.client.do("PUT", "/organizations/audience/lists/"+id, params)
	if err != nil {
		return nil, err
	}
	var list AudienceList
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, err
	}
	return &list, nil
}

func (r *AudienceListsResource) Delete(id string) error {
	_, err := r.client.do("DELETE", "/organizations/audience/lists/"+id, nil)
	return err
}

func (r *AudienceListsResource) AddContact(params AddContactParams) error {
	_, err := r.client.do("POST", "/organizations/audience/contacts", params)
	return err
}

func (r *AudienceListsResource) ListContacts(listId string) ([]Contact, error) {
	b, err := r.client.do("GET", "/organizations/audience/contacts?listId="+listId, nil)
	if err != nil {
		return nil, err
	}
	var contacts []Contact
	if err := json.Unmarshal(b, &contacts); err != nil {
		return nil, err
	}
	return contacts, nil
}

type Contact struct {
	Email    string            `json:"email"`
	Name     string            `json:"name,omitempty"`
	ListId   string            `json:"listId"`
	Fields   map[string]string `json:"fields,omitempty"`
}
