package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/contextkeys"
)

// ProfileInfo соответствует данным одного профиля в ответе.
type ProfileInfo struct {
	FirstName string  `json:"firstName"`
	LastName  string  `json:"lastName"`
	AvatarURL *string `json:"avatar_url"`
}

// BatchProfileResponse соответствует всей структуре ответа от batch-get.
type BatchProfileResponse struct {
	Profiles map[int64]ProfileInfo `json:"profiles"`
}

type ProfileClient interface {
	GetProfilesInfo(ctx context.Context, userIDs []int64) (map[int64]ProfileInfo, error)
}

type httpProfileClient struct {
	client  *http.Client
	baseURL string
}

func NewHTTPProfileClient(baseURL string) ProfileClient {
	return &httpProfileClient{
		client:  &http.Client{Timeout: 5 * time.Second},
		baseURL: baseURL,
	}
}

func (c *httpProfileClient) GetProfilesInfo(ctx context.Context, userIDs []int64) (map[int64]ProfileInfo, error) {
	if len(userIDs) == 0 {
		return make(map[int64]ProfileInfo), nil
	}

	strIDs := make([]string, len(userIDs))
	for i, id := range userIDs {
		strIDs[i] = strconv.FormatInt(id, 10)
	}

	reqBody, err := json.Marshal(map[string][]string{
		"userIds": strIDs,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal profile request body: %w", err)
	}

	fullURL := c.baseURL + "/api/v1/profiles/batch-get"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fullURL, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create profiles request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	if authToken, ok := ctx.Value(contextkeys.AuthTokenKey).(string); ok && authToken != "" {
		req.Header.Set("Authorization", authToken)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute profiles request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("profile service returned non-200 status: %d", resp.StatusCode)
	}

	var batchResponse BatchProfileResponse
	if err := json.NewDecoder(resp.Body).Decode(&batchResponse); err != nil {
		return nil, fmt.Errorf("failed to decode profiles response: %w", err)
	}

	return batchResponse.Profiles, nil
}
