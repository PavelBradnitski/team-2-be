package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/contextkeys"
)

// UserServiceClient - это клиент для взаимодействия с user-service.
type UserServiceClient struct {
	client  *http.Client
	baseURL string 
}


// BatchGetProfilesResponse - структура ответа для batch-get эндпоинта user-service
type BatchGetProfilesResponse struct {
	Profiles map[string]int64 `json:"profiles"`
}

func NewUserServiceClient(baseURL string) *UserServiceClient {
	return &UserServiceClient{
		client:  &http.Client{},
		baseURL: baseURL,
	}
}

// GetProfileIDsForUserIDs делает запрос к user-service и возвращает карту [userID] -> profileID
func (c *UserServiceClient) GetProfileIDsForUserIDs(ctx context.Context, userIDs []int64) (map[int64]int64, error) {
	url := fmt.Sprintf("%s/api/v1/users/batch-get-profiles", c.baseURL)

	// stringUserIDs := make([]string, len(userIDs))
	// for i, id := range userIDs {
	// 	stringUserIDs[i] = strconv.FormatInt(id, 10)
	// }

	reqBody, err := json.Marshal(map[string][]int64{"user_ids": userIDs})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request to user-service: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	if token, ok := ctx.Value(contextkeys.AuthTokenKey).(string); ok && token != "" {
		req.Header.Set("Authorization", token)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request to user-service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("user-service returned non-200 status: %d", resp.StatusCode)
	}

	var serviceResp BatchGetProfilesResponse
	if err := json.NewDecoder(resp.Body).Decode(&serviceResp); err != nil {
		return nil, fmt.Errorf("failed to decode response from user-service: %w", err)
	}

	result := make(map[int64]int64, len(serviceResp.Profiles))
	for userIDStr, profileID := range serviceResp.Profiles {
		userID, _ := strconv.ParseInt(userIDStr, 10, 64)
		if userID != 0 {
			result[userID] = profileID
		}
	}

	return result, nil
}
