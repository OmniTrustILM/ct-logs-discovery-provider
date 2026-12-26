package model

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestUnmarshalDataAttributesWithStringContent(t *testing.T) {
	JSON_STRING := `
[
	{
		"name": "data_domain",
		"content": [
			{
				"data": "sslmate.com"
			}
		],
        "contentType": "string",
        "uuid": "80ca4681-01a3-45c0-a606-ea46990eba6d"
	}
]	
`
	result := UnmarshalAttributes(context.Background(), []byte(JSON_STRING))

	if len(result) != 1 {
		t.Errorf("Expected 1 attribute, got %d", len(result))
	}
}

func TestUnmarshalMetadataAttributesWithStringContent(t *testing.T) {
	JSON_STRING := `
[
	{
		"uuid": "8929217a-c42b-4eee-995f-c999cf7d1f12",
		"name": "metadata_failureReason",
		"description": "Reason for the failure of the discovery process.",
		"content": [
			{
				"reference": "failureReason",
				"data": "You have exceeded the domain search rate limit for the SSLMate CT Search API.  Please try again later, or authenticate with an API key, which you can obtain by signing up at <https://sslmate.com/signup?for=ct_search_api>."
			}
		],
		"type": "meta",
		"contentType": "string",
		"properties": {
			"label": "Failure Reason",
			"visible": true
		}
	}
]
`
	result := UnmarshalAttributes(context.Background(), []byte(JSON_STRING))

	if len(result) != 1 {
		t.Errorf("Expected 1 attribute, got %d", len(result))
	}
}

func TestUnmarshalCredentialContentDoesNotLogTheSecret(t *testing.T) {
	const secret = "test-key"
	tests := map[string]struct {
		content  string
		wantLogs int
	}{
		"credential":         {`{"data":{"name":"k","attributes":[{"name":"apiKey","contentType":"secret","content":[{"data":{"secret":"test-key"}}]}]}}`, 0},
		"invalid credential": {`{"data":{"name":1,"attributes":[{"name":"apiKey","contentType":"secret","content":[{"data":{"secret":"test-key"}}]}]}}`, 1},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			core, logs := observer.New(zap.DebugLevel)
			previous := log
			log = zap.New(core)
			defer func() { log = previous }()

			content := unmarshalAttributeContent(t.Context(), []byte(tt.content), CREDENTIAL).(CredentialAttributeContent)

			got := content.Data.Attributes[0].Content[0].(SecretAttributeContent).Data.Secret
			if got != secret {
				t.Errorf("secret: got %q, want %q", got, secret)
			}
			if logs.Len() != tt.wantLogs {
				t.Errorf("log entries: got %d, want %d", logs.Len(), tt.wantLogs)
			}
			for _, entry := range logs.All() {
				if strings.Contains(fmt.Sprint(entry.Message, entry.ContextMap()), secret) {
					t.Errorf("the log entry contains the secret: %s", entry.Message)
				}
			}
		})
	}
}
