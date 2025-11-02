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

// CommentResponse представляет собой комментарий в формате ответа API.
type CommentResponse struct {
	ID        int64      `json:"id" example:"1"`
	Text      string     `json:"text" example:"This is a great document!"`
	CreatedAt time.Time  `json:"created_at" example:"2025-10-21T15:04:05Z"`
	Author    AuthorInfo `json:"author"`
}

// AuthorInfo представляет публичную информацию об авторе.
type AuthorInfo struct {
	ID        int64  `json:"id" example:"123"`
	FirstName string `json:"first_name,omitempty" example:"John"`
	LastName  string `json:"last_name,omitempty" example:"Doe"`
	AvatarURL string `json:"avatar_url,omitempty" example:"https://example.com/avatar.png"`
}

// InteractionData содержит всю информацию о взаимодействиях для одного документа.
type InteractionData struct {
	DocumentID            int64             `json:"document_id"`
	Likes                 int               `json:"likes"`
	LikedBy               []int64           `json:"liked_by"`
	Comments              []CommentResponse `json:"comments"`
	ViewedBy              []int64           `json:"viewed_by"`
	IsViewedByCurrentUser bool              `json:"is_viewed_by_current_user"`
}

type InteractionClient interface {
	GetInteractionsForDocuments(ctx context.Context, docIDs []int64, userID int64) (map[int64]InteractionData, error)
}

type httpInteractionClient struct {
	client  *http.Client
	baseURL string
}

func NewHTTPInteractionClient(baseURL string) InteractionClient {
	return &httpInteractionClient{
		client:  &http.Client{Timeout: 5 * time.Second},
		baseURL: baseURL,
	}
}

func (c *httpInteractionClient) GetInteractionsForDocuments(ctx context.Context, docIDs []int64, userID int64) (map[int64]InteractionData, error) {
	baseURL := c.baseURL + "/internal/interactions/data"
	params := url.Values{}

	if len(docIDs) > 0 {
		strIDs := make([]string, len(docIDs))
		for i, id := range docIDs {
			strIDs[i] = strconv.FormatInt(id, 10)
		}
		params.Add("doc_ids", strings.Join(strIDs, ","))
	}

	params.Add("current_user_id", strconv.FormatInt(userID, 10))

	fullURL := baseURL + "?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create interactions request: %w", err)
	}

	if authToken, ok := ctx.Value(contextkeys.AuthTokenKey).(string); ok && authToken != "" {
		req.Header.Set("Authorization", authToken)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute interactions request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("interaction service returned non-200 status: %d", resp.StatusCode)
	}
	var result map[int64]InteractionData

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode interactions response: %w", err)
	}

	return result, nil
}
