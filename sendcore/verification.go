package sendcore

import "encoding/json"

type VerificationResource struct {
	client *Client
}

func (r *VerificationResource) Verify(params VerifyEmailParams) (*VerifyEmailResponse, error) {
	b, err := r.client.do("POST", "/email-verification/verify", params)
	if err != nil {
		return nil, err
	}
	var resp VerifyEmailResponse
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (r *VerificationResource) Batch(params BatchVerifyParams) (*BatchVerifyResponse, error) {
	b, err := r.client.do("POST", "/email-verification/batch-verify", params)
	if err != nil {
		return nil, err
	}
	var resp BatchVerifyResponse
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
