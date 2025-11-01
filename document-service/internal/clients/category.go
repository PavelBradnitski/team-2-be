package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/contextkeys"
)

// CategoryInfo соответствует ответу от category-service.
type CategoryInfo struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// CategoryClient определяет интерфейс для взаимодействия с сервисом категорий.
type CategoryClient interface {
	GetCategoriesInfo(ctx context.Context, categoryIDs []int64) (map[int64]CategoryInfo, error)
}

type httpCategoryClient struct {
	client  *http.Client
	baseURL string
}

func NewHTTPCategoryClient(baseURL string) CategoryClient {
	return &httpCategoryClient{
		client:  &http.Client{Timeout: 5 * time.Second},
		baseURL: baseURL,
	}
}

func (c *httpCategoryClient) GetCategoriesInfo(ctx context.Context, categoryIDs []int64) (map[int64]CategoryInfo, error) {
	if len(categoryIDs) == 0 {
		return make(map[int64]CategoryInfo), nil
	}

	// Формируем URL с query-параметром ?ids=id1,id2,id3
	params := url.Values{}
	strIDs := make([]string, len(categoryIDs))
	for i, id := range categoryIDs {
		strIDs[i] = strconv.FormatInt(id, 10)
	}
	params.Add("ids", strings.Join(strIDs, ","))
	fullURL := c.baseURL + "/api/v1/categories?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create categories request: %w", err)
	}

	if authToken, ok := ctx.Value(contextkeys.AuthTokenKey).(string); ok && authToken != "" {
		req.Header.Set("Authorization", authToken)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute categories request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("category service returned non-200 status: %d", resp.StatusCode)
	}

	var categories []CategoryInfo
	if err := json.NewDecoder(resp.Body).Decode(&categories); err != nil {
		return nil, fmt.Errorf("failed to decode categories response: %w", err)
	}

	result := make(map[int64]CategoryInfo, len(categories))
	for _, cat := range categories {
		result[cat.ID] = cat
	}

	return result, nil
}
