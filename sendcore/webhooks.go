package sendcore

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

type WebhooksResource struct {
	client *Client
}

func (r *WebhooksResource) VerifySignature(payload, signature, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}
