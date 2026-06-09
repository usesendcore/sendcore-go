package sendcore

import "encoding/json"

type DomainsResource struct {
	client *Client
}

func (r *DomainsResource) List() ([]Domain, error) {
	b, err := r.client.do("GET", "/domains", nil)
	if err != nil {
		return nil, err
	}
	var domains []Domain
	if err := json.Unmarshal(b, &domains); err != nil {
		return nil, err
	}
	return domains, nil
}

func (r *DomainsResource) Add(params Domain) (*Domain, error) {
	b, err := r.client.do("POST", "/domains", params)
	if err != nil {
		return nil, err
	}
	var domain Domain
	if err := json.Unmarshal(b, &domain); err != nil {
		return nil, err
	}
	return &domain, nil
}

func (r *DomainsResource) Remove(id string) error {
	_, err := r.client.do("DELETE", "/domains/"+id, nil)
	return err
}

func (r *DomainsResource) Verify(id string) (*Domain, error) {
	b, err := r.client.do("POST", "/domains/"+id+"/verify", nil)
	if err != nil {
		return nil, err
	}
	var domain Domain
	if err := json.Unmarshal(b, &domain); err != nil {
		return nil, err
	}
	return &domain, nil
}

func (r *DomainsResource) GetDNSRecords(id string) ([]DnsRecord, error) {
	b, err := r.client.do("GET", "/domains/"+id+"/dns", nil)
	if err != nil {
		return nil, err
	}
	var records []DnsRecord
	if err := json.Unmarshal(b, &records); err != nil {
		return nil, err
	}
	return records, nil
}

func (r *DomainsResource) Health(id string) (*Domain, error) {
	b, err := r.client.do("GET", "/domains/"+id+"/health", nil)
	if err != nil {
		return nil, err
	}
	var domain Domain
	if err := json.Unmarshal(b, &domain); err != nil {
		return nil, err
	}
	return &domain, nil
}
