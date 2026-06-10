package sendcore

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://api.sendcore.io"
	defaultTimeout = 30 * time.Second
	defaultRetries = 3
	version        = "1.0.0"
	userAgent      = "sendcore-go/" + version
)

type Client struct {
	apiKey  string
	baseURL string
	timeout time.Duration
	retries int
	http    *http.Client

	Emails        *EmailsResource
	Domains       *DomainsResource
	Contacts      *ContactsResource
	Broadcasts    *BroadcastsResource
	AudienceLists *AudienceListsResource
	Templates     *TemplatesResource
	Suppressions  *SuppressionsResource
	APIKeys       *APIKeysResource
	Verify        *VerificationResource
	Analytics     *AnalyticsResource
	Webhooks      *WebhooksResource
	Workflows     *WorkflowsResource
	AgentInboxes  *AgentInboxesResource
}

func New(apiKeyOrConfig interface{}) (*Client, error) {
	cfg, ok := apiKeyOrConfig.(string)
	if ok {
		c := &Client{
			apiKey:  cfg,
			baseURL: defaultBaseURL,
			timeout: defaultTimeout,
			retries: defaultRetries,
			http:    &http.Client{Timeout: defaultTimeout},
		}
		c.init()
		return c, nil
	}

	config, ok := apiKeyOrConfig.(Config)
	if !ok {
		return nil, fmt.Errorf("sendcore: expected string (api key) or Config struct, got %T", apiKeyOrConfig)
	}

	if config.APIKey == "" {
		return nil, fmt.Errorf("sendcore: API key is required")
	}

	baseURL := config.BaseURL
	if baseURL == "" {
		baseURL = defaultBaseURL
	}

	timeout := config.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}

	retries := config.Retries
	if retries == 0 {
		retries = defaultRetries
	}

	c := &Client{
		apiKey:  config.APIKey,
		baseURL: strings.TrimRight(baseURL, "/"),
		timeout: timeout,
		retries: retries,
		http:    &http.Client{Timeout: timeout},
	}

	c.init()
	return c, nil
}

func (c *Client) init() {
	c.Emails = &EmailsResource{client: c}
	c.Domains = &DomainsResource{client: c}
	c.Contacts = &ContactsResource{client: c}
	c.Broadcasts = &BroadcastsResource{client: c}
	c.AudienceLists = &AudienceListsResource{client: c}
	c.Templates = &TemplatesResource{client: c}
	c.Suppressions = &SuppressionsResource{client: c}
	c.APIKeys = &APIKeysResource{client: c}
	c.Verify = &VerificationResource{client: c}
	c.Analytics = &AnalyticsResource{client: c}
	c.Webhooks = &WebhooksResource{client: c}
	c.Workflows = &WorkflowsResource{client: c}
	c.AgentInboxes = &AgentInboxesResource{client: c}
}

func (c *Client) do(method, path string, body interface{}) ([]byte, error) {
	url := c.baseURL + "/api/v1" + path

	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("sendcore: failed to marshal request body: %w", err)
		}
	}

	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		var reqBody io.Reader
		if bodyBytes != nil {
			reqBody = bytes.NewReader(bodyBytes)
		}

		req, err := http.NewRequest(method, url, reqBody)
		if err != nil {
			return nil, fmt.Errorf("sendcore: failed to create request: %w", err)
		}

		req.Header.Set("x-api-key", c.apiKey)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", userAgent)

		resp, err := c.http.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("sendcore: request failed: %w", err)
			if attempt < c.retries {
				time.Sleep(backoff(attempt))
				continue
			}
			return nil, lastErr
		}

		respBody, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("sendcore: failed to read response body: %w", err)
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return respBody, nil
		}

		sendCoreErr := &SendCoreError{
			StatusCode: resp.StatusCode,
			Message:    http.StatusText(resp.StatusCode),
		}

		if len(respBody) > 0 {
			if err := json.Unmarshal(respBody, sendCoreErr); err == nil {
				if sendCoreErr.Message == "" {
					sendCoreErr.Message = http.StatusText(resp.StatusCode)
				}
			}
		}

		if shouldRetry(resp.StatusCode) && attempt < c.retries {
			lastErr = sendCoreErr
			time.Sleep(backoff(attempt))
			continue
		}

		return nil, sendCoreErr
	}

	return nil, lastErr
}

func shouldRetry(statusCode int) bool {
	return statusCode == 408 || statusCode == 429 || (statusCode >= 500 && statusCode < 600)
}

func backoff(attempt int) time.Duration {
	return time.Duration(math.Pow(2, float64(attempt))) * time.Second
}
