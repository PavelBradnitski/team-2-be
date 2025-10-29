package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/fx"
)

// DTO для запроса и ответа от profile-service
type createProfileRequest struct {
	// Id        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type createProfileResponse struct {
	ID string `json:"id"`
}

type ProfileServiceParams struct {
	fx.In // Обязательно для Fx

	BaseURL string `name:"baseURL"`
}

// ProfileServiceClient - клиент для взаимодействия с profile-service.
type ProfileServiceClient struct {
	baseURL    string `name:"baseURL"`
	httpClient *http.Client
}

// NewProfileServiceClient создает новый экземпляр клиента.
func NewProfileServiceClient(params ProfileServiceParams) *ProfileServiceClient {
	return &ProfileServiceClient{
		baseURL: params.BaseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second, // Устанавливаем таймаут для запросов
		},
	}
}

func (c *ProfileServiceClient) CreateProfile(ctx context.Context, firstName, lastName, authToken string) (string, error) {
	reqBody := createProfileRequest{
		// Id:        "5",
		FirstName: firstName,
		LastName:  lastName,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("ошибка маршалинга запроса к profile-service: %w", err)
	}

	url := c.baseURL + "/api/v1/profile"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("ошибка создания запроса к profile-service: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("ошибка при вызове profile-service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("profile-service ответил с ошибкой: статус %d", resp.StatusCode)
	}

	var respBody createProfileResponse
	if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
		return "", fmt.Errorf("ошибка декодирования ответа от profile-service: %w", err)
	}

	// Пока что поле ID в profile-service неверное, поэтому для теста будем использовать заглушку.
	// В будущем, когда profile-service будет возвращать корректный ID, эту строку нужно будет заменить.
	// return respBody.ID, nil // <-- Так будет в будущем

	// --- ВРЕМЕННОЕ РЕШЕНИЕ (ЗАГЛУШКА) ---
	return respBody.ID, nil
}
