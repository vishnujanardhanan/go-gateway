package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"go-gateway/config"
)

type LambdaProxy struct {
	cfg *config.Config
}

func NewLambdaProxy(cfg *config.Config) *LambdaProxy {
	return &LambdaProxy{cfg: cfg}
}

func (p *LambdaProxy) ForwardToLambda(w http.ResponseWriter, r *http.Request) {
	target := r.Header.Get("X-Backend-Target")

	var lambdaConfig config.LambdaConfig
	switch strings.ToLower(target) {
	case "aws":
		lambdaConfig = p.cfg.AWSLambda
	case "azure":
		lambdaConfig = p.cfg.AzureLambda
	default:
		http.Error(w, `{"error": "X-Backend-Target header required: aws or azure"}`, http.StatusBadRequest)
		return
	}

	if lambdaConfig.FunctionURL == "" {
		http.Error(w, `{"error": "Backend not configured"}`, http.StatusServiceUnavailable)
		return
	}

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, `{"error": "Failed to read request body"}`, http.StatusBadRequest)
		return
	}

	// Create Lambda payload
	lambdaPayload := map[string]interface{}{
		"httpMethod":  r.Method,
		"path":        r.URL.Path,
		"headers":     p.filterHeaders(r.Header),
		"queryParams": p.getQueryParams(r),
		"body":        string(body),
		"requestContext": map[string]interface{}{
			"requestId":   generateRequestID(),
			"sourceIp":    getClientIP(r),
			"requestTime": time.Now().Format(time.RFC3339),
		},
	}

	jsonPayload, err := json.Marshal(lambdaPayload)
	if err != nil {
		http.Error(w, `{"error": "Failed to create request payload"}`, http.StatusInternalServerError)
		return
	}

	// Call backend
	resp, err := p.invokeBackend(lambdaConfig, jsonPayload, r.Method)
	if err != nil {
		http.Error(w, `{"error": "Backend request failed: `+err.Error()+`"}`, http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Forward response
	p.forwardResponse(w, resp)
}

func (p *LambdaProxy) invokeBackend(config config.LambdaConfig, payload []byte, method string) (*http.Response, error) {
	client := &http.Client{Timeout: 30 * time.Second}

	req, err := http.NewRequest("POST", config.FunctionURL, bytes.NewBuffer(payload))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	if config.APIKey != "" {
		req.Header.Set("x-api-key", config.APIKey)
	}
	req.Header.Set("X-Gateway-Request", "true")
	req.Header.Set("X-Original-Method", method)

	return client.Do(req)
}

func (p *LambdaProxy) forwardResponse(w http.ResponseWriter, backendResp *http.Response) {
	// Copy headers
	for key, values := range backendResp.Header {
		if !strings.HasPrefix(strings.ToLower(key), "x-amzn-") {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}
	}

	w.WriteHeader(backendResp.StatusCode)
	io.Copy(w, backendResp.Body)
}

func (p *LambdaProxy) filterHeaders(headers http.Header) map[string]string {
	filtered := make(map[string]string)
	for key, values := range headers {
		lowerKey := strings.ToLower(key)
		if lowerKey != "authorization" &&
			lowerKey != "x-backend-target" &&
			!strings.HasPrefix(lowerKey, "x-forwarded-") &&
			!strings.HasPrefix(lowerKey, "x-amz-") {
			filtered[key] = values[0]
		}
	}
	return filtered
}

func (p *LambdaProxy) getQueryParams(r *http.Request) map[string]string {
	params := make(map[string]string)
	for key, values := range r.URL.Query() {
		params[key] = values[0]
	}
	return params
}

func generateRequestID() string {
	return fmt.Sprintf("gateway-%d", time.Now().UnixNano())
}

func getClientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		return strings.Split(forwarded, ",")[0]
	}
	return r.RemoteAddr
}
