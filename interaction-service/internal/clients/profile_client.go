package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"go.uber.org/fx"
)

// ProfileInfo - структура для одного профиля в ответе от сервиса.
type ProfileInfo struct {
	ID        int64   `json:"id"`
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	AvatarURL *string `json:"avatar_url,omitempty"`
}

// GetProfilesRequest - тело запроса для получения нескольких профилей.
type GetProfilesRequest struct {
	IDs []int64 `json:"ids"`
}

type ProfileServiceParams struct {
	fx.In // Обязательно для Fx

	Logger  *slog.Logger
	BaseURL string `name:"baseURL"`
}

// ProfileServiceClient - клиент для взаимодействия с profile-service.
type ProfileServiceClient struct {
	baseURL    string `name:"baseURL"`
	httpClient *http.Client
	log        *slog.Logger
}

// NewProfileServiceClient создает новый экземпляр клиента.
func NewProfileServiceClient(params ProfileServiceParams) *ProfileServiceClient {
	return &ProfileServiceClient{
		baseURL: params.BaseURL,
		log:     params.Logger,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *ProfileServiceClient) GetProfilesByIDs(ctx context.Context, profileIDs []int64, authToken string) (map[int64]ProfileInfo, error) {
	log := c.log.With(slog.String("service", "profile-service"), slog.String("method", "GetProfilesByIDs"))

	// Если список ID пуст, нет смысла делать запрос.
	if len(profileIDs) == 0 {
		return make(map[int64]ProfileInfo), nil
	}

	log.Info("Отправка запроса на получение профилей", slog.Int("count", len(profileIDs)))

	reqBody := GetProfilesRequest{IDs: profileIDs}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		log.Error("Ошибка маршалинга запроса", slog.Any("error", err))
		return nil, fmt.Errorf("ошибка маршалинга запроса к profile-service: %w", err)
	}

	url := c.baseURL + "/api/v1/profiles"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Error("Ошибка создания HTTP-запроса", slog.Any("error", err))
		return nil, fmt.Errorf("ошибка создания запроса к profile-service: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Error("Ошибка выполнения HTTP-запроса", slog.Any("error", err))
		return nil, fmt.Errorf("ошибка при вызове profile-service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Warn("profile-service ответил с ошибкой при получении профилей",
			slog.Int("status_code", resp.StatusCode),
			slog.String("response_body", string(bodyBytes)),
		)
		return nil, fmt.Errorf("profile-service ответил с ошибкой: статус %d", resp.StatusCode)
	}

	var profilesSlice []ProfileInfo
	if err := json.NewDecoder(resp.Body).Decode(&profilesSlice); err != nil {
		log.Error("Ошибка декодирования ответа", slog.Any("error", err))
		return nil, fmt.Errorf("ошибка декодирования ответа от profile-service: %w", err)
	}

	profilesMap := make(map[int64]ProfileInfo, len(profilesSlice))
	for _, p := range profilesSlice {
		profilesMap[p.ID] = p
	}

	return profilesMap, nil
}
