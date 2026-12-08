package chapa

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"pms-backend/internal/domain"
)

type HTTPChapaGateway struct {
	client *http.Client
}

func NewHTTPChapaGateway() *HTTPChapaGateway {
	return &HTTPChapaGateway{
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

func (g *HTTPChapaGateway) InitializeTransaction(ctx context.Context, secretKey string, payload map[string]interface{}) (map[string]interface{}, error) {
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.chapa.co/v1/transaction/initialize", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+secretKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, domain.NewError(domain.ErrExternalGateway, "Failed to contact Chapa")
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(resp.Body)
	var out map[string]interface{}
	_ = json.Unmarshal(respBytes, &out)
	if resp.StatusCode >= 400 {
		return nil, domain.NewError(domain.ErrBadRequest, fmt.Sprintf("Chapa error: %s", string(respBytes)))
	}
	return out, nil
}

func (g *HTTPChapaGateway) VerifyTransaction(ctx context.Context, secretKey, txRef string) (bool, map[string]interface{}, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.chapa.co/v1/transaction/verify/"+url.PathEscape(txRef), nil)
	if err != nil {
		return false, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+secretKey)

	resp, err := g.client.Do(req)
	if err != nil {
		return false, nil, domain.NewError(domain.ErrExternalGateway, "Failed to verify Chapa transaction")
	}
	defer resp.Body.Close()

	var out map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&out)

	statusStr, _ := out["status"].(string)
	if data, ok := out["data"].(map[string]interface{}); ok {
		if dStatus, _ := data["status"].(string); dStatus == "success" {
			return true, out, nil
		}
	}
	return statusStr == "success", out, nil
}
