package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/openziti/zrok/controller/config"
	"github.com/openziti/zrok/rest_model_zrok"
	"github.com/openziti/zrok/sdk/golang/sdk"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
)

type ShareValidationRequest struct {
	AccountID   int64  `json:"account_id"`
	Email       string `json:"email"`
	ShareMode   string `json:"share_mode"`
	BackendMode string `json:"backend_mode"`
	Reserved    bool   `json:"reserved"`
	UniqueName  string `json:"unique_name,omitempty"`
	Target      string `json:"target,omitempty"`
	ShareToken  string `json:"share_token,omitempty"`
	Timestamp   string `json:"timestamp"`
}

type ShareValidationResponse struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason,omitempty"`
}

func validateShareWithExternalService(cfg *config.ExternalValidationConfig, principal *rest_model_zrok.Principal, shareMode sdk.ShareMode, backendMode sdk.BackendMode, reserved bool, uniqueName string, target string, shareToken string) error {
	if !cfg.Enabled || cfg.Url == "" {
		logrus.Debug("external validation disabled or URL not configured")
		return nil
	}

	// Create validation request
	req := ShareValidationRequest{
		AccountID:   principal.ID,
		Email:       principal.Email,
		ShareMode:   string(shareMode),
		BackendMode: string(backendMode),
		Reserved:    reserved,
		UniqueName:  uniqueName,
		Target:      target,
		ShareToken:  shareToken,
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	}

	// Serialize to JSON
	jsonData, err := json.Marshal(req)
	if err != nil {
		return errors.Wrap(err, "error marshaling validation request")
	}

	// Create HTTP client with timeout
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 10 * time.Second
	}

	client := &http.Client{
		Timeout: timeout,
	}

	// Create HTTP request
	httpReq, err := http.NewRequest("POST", cfg.Url, bytes.NewBuffer(jsonData))
	if err != nil {
		return errors.Wrap(err, "error creating HTTP request")
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", "zrok-controller/1.0")

	// Add custom headers from configuration
	for key, value := range cfg.Headers {
		httpReq.Header.Set(key, value)
	}

	logrus.Debugf("sending external validation request to %s for account %s", cfg.Url, principal.Email)

	// Execute request
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	httpReq = httpReq.WithContext(ctx)

	resp, err := client.Do(httpReq)
	if err != nil {
		return errors.Wrap(err, "error making HTTP request to external validation service")
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return errors.Errorf("external validation service returned status %d", resp.StatusCode)
	}

	// Parse response
	var validationResp ShareValidationResponse
	if err := json.NewDecoder(resp.Body).Decode(&validationResp); err != nil {
		return errors.Wrap(err, "error decoding validation response")
	}

	// Check result
	if !validationResp.Allowed {
		logrus.Warnf("external validation denied share for account %s: %s", principal.Email, validationResp.Reason)
		return errors.Errorf("external validation denied: %s", validationResp.Reason)
	}

	logrus.Debugf("external validation approved share for account %s", principal.Email)
	return nil
}
