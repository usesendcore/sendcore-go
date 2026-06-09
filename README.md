# SendCore Go SDK

Go client library for the [SendCore](https://sendcore.io) email API.

## Installation

```bash
go get github.com/elastodev/sendcore-go
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/elastodev/sendcore-go/sendcore"
)

func main() {
    client, err := sendcore.New("your-api-key")
    if err != nil {
        panic(err)
    }

    // Send an email
    resp, err := client.Emails.Send(sendcore.SendEmailParams{
        From:    "sender@example.com",
        To:      []string{"recipient@example.com"},
        Subject: "Hello from SendCore",
        Html:    "<h1>Hello!</h1>",
    })
    if err != nil {
        panic(err)
    }
    fmt.Printf("Email sent: %s (status: %s)\n", resp.Id, resp.Status)
}
```

## Configuration

```go
client, err := sendcore.New(sendcore.Config{
    APIKey:  "your-api-key",
    BaseURL: "https://api.sendcore.io",
    Timeout: 30 * time.Second,
    Retries: 3,
})
```

## Resources

### Emails

```go
// Send an email
resp, err := client.Emails.Send(params)

// Get email logs
logs, err := client.Emails.Logs(page, limit)

// Get single email log
log, err := client.Emails.GetLog(id)

// Get email stats
stats, err := client.Emails.Stats()

// Get email analytics
analytics, err := client.Emails.Analytics(days)
```

### Domains

```go
// List all domains
domains, err := client.Domains.List()

// Add a new domain
domain, err := client.Domains.Add(sendcore.Domain{Name: "example.com"})

// Remove a domain
err := client.Domains.Remove(id)

// Verify a domain
domain, err := client.Domains.Verify(id)

// Get DNS records
records, err := client.Domains.GetDNSRecords(id)

// Check domain health
domain, err := client.Domains.Health(id)
```

### Contacts

```go
// Subscribe a contact
err := client.Contacts.Subscribe(sendcore.SubscribeParams{
    Email:  "user@example.com",
    ListId: "list-id",
    Name:   "John Doe",
})

// Unsubscribe a contact
err := client.Contacts.Unsubscribe(sendcore.UnsubscribeParams{
    Email:  "user@example.com",
    ListId: "list-id",
})
```

### Broadcasts

```go
// List broadcasts
broadcasts, err := client.Broadcasts.List()

// Get a broadcast
broadcast, err := client.Broadcasts.Get(id)

// Create a broadcast
broadcast, err := client.Broadcasts.Create(params)

// Update a broadcast
broadcast, err := client.Broadcasts.Update(id, params)

// Delete a broadcast
err := client.Broadcasts.Delete(id)

// Send a broadcast
broadcast, err := client.Broadcasts.Send(id)

// Schedule a broadcast
broadcast, err := client.Broadcasts.Schedule(id, map[string]interface{}{
    "scheduledAt": "2025-01-01T00:00:00Z",
})
```

### Audience Lists

```go
// List audience lists
lists, err := client.AudienceLists.List()

// Create an audience list
list, err := client.AudienceLists.Create(params)

// Update an audience list
list, err := client.AudienceLists.Update(id, params)

// Delete an audience list
err := client.AudienceLists.Delete(id)

// Add a contact to a list
err := client.AudienceLists.AddContact(sendcore.AddContactParams{
    Email:  "user@example.com",
    ListId: "list-id",
})

// List contacts in a list
contacts, err := client.AudienceLists.ListContacts(listId)
```

### Templates

```go
// List templates
templates, err := client.Templates.List()

// Get a template
tmpl, err := client.Templates.Get(id)

// Create a template
tmpl, err := client.Templates.Create(params)

// Update a template
tmpl, err := client.Templates.Update(id, params)

// Delete a template
err := client.Templates.Delete(id)
```

### Suppressions

```go
// List suppressions
suppressions, err := client.Suppressions.List(sendcore.SuppressionListParams{
    Page:   1,
    Limit:  50,
    Search: "example.com",
})

// Add a suppression
suppression, err := client.Suppressions.Add(sendcore.AddSuppressionParams{
    Email:  "spam@example.com",
    Reason: "Spam complaint",
})

// Remove a suppression
err := client.Suppressions.Remove(id)
```

### API Keys

```go
// List API keys
keys, err := client.APIKeys.List()

// Create an API key
resp, err := client.APIKeys.Create(map[string]string{"name": "My Key"})

// Create an MCP API key
resp, err := client.APIKeys.CreateMCP("My MCP Key")

// Revoke an API key
err := client.APIKeys.Revoke(id)
```

### Verification

```go
// Verify a single email
resp, err := client.Verify.Verify(sendcore.VerifyEmailParams{
    Email: "user@example.com",
})

// Batch verify emails
resp, err := client.Verify.Batch(sendcore.BatchVerifyParams{
    Emails: []string{"a@example.com", "b@example.com"},
})
```

### Analytics

```go
// Get email analytics
analytics, err := client.Analytics.Get(days)

// Get email stats
stats, err := client.Analytics.Stats()
```

### Webhooks

```go
// Verify a webhook signature
valid := client.Webhooks.VerifySignature(payload, signature, secret)
```

### Workflows

```go
// List workflows
workflows, err := client.Workflows.List()

// Get a workflow
workflow, err := client.Workflows.Get(id)

// Create a workflow
workflow, err := client.Workflows.Create(params)

// Update a workflow
workflow, err := client.Workflows.Update(id, params)

// Delete a workflow
err := client.Workflows.Delete(id)

// Activate a workflow
workflow, err := client.Workflows.Activate(id)

// Pause a workflow
workflow, err := client.Workflows.Pause(id)

// Add a step
step, err := client.Workflows.AddStep(workflowId, params)

// Update a step
step, err := client.Workflows.UpdateStep(stepId, params)

// Delete a step
err := client.Workflows.DeleteStep(stepId)

// Get executions
executions, err := client.Workflows.GetExecutions(workflowId)

// Get a single execution
execution, err := client.Workflows.GetExecution(executionId)

// Test a workflow
execution, err := client.Workflows.Test(workflowId, contactId)
```

## Error Handling

```go
resp, err := client.Emails.Send(params)
if err != nil {
    if sendcore.IsSendCoreError(err) {
        scErr := err.(*sendcore.SendCoreError)
        switch {
        case scErr.IsRateLimited():
            fmt.Println("Rate limited, retry later")
        case scErr.IsUnauthorized():
            fmt.Println("Invalid API key")
        case scErr.IsServerError():
            fmt.Println("Server error, try again")
        }
        fmt.Printf("Status: %d, Message: %s\n", scErr.StatusCode, scErr.Message)
    } else {
        fmt.Printf("Unexpected error: %v\n", err)
    }
}
```
