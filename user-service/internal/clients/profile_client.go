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

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/contextkeys"
	"go.uber.org/fx"
)

// DTO для запроса и ответа от profile-service
type createProfileRequest struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

type createProfileResponse struct {
	ID int64 `json:"id"`
}

// ProfileInfo - структура для одного профиля в ответе от сервиса.
type ProfileInfo struct {
	ID        int64   `json:"id"`
	FirstName string  `json:"firstName"`
	LastName  string  `json:"lastName"`
	AvatarURL *string `json:"avatar_url"`
}

// GetProfilesRequest - тело запроса для получения нескольких профилей.
type GetProfilesRequest struct {
	IDs []string `json:"userIds"`
}
type BatchProfileResponse struct {
	Profiles map[int64]ProfileInfo `json:"profiles"`
}
type ProfileServiceParams struct {
	fx.In // Обязательно для Fx

	Logger  *slog.Logger
	BaseURL string `name:"baseURL"`
}

// ProfileServiceClient - клиент для взаимодействия с profile-service.
type httpProfileServiceClient struct {
	baseURL    string `name:"baseURL"`
	httpClient *http.Client
	log        *slog.Logger
}

type SearchProfilesResponse struct {
	ProfileIDs []int64 `json:"profile_ids"`
}

// ProfileServiceClient определяет контракт для клиента profile-service.
type ProfileServiceClient interface {
	CreateProfile(ctx context.Context, firstName, lastName string) (int64, error)
	DeleteProfile(ctx context.Context, profileID string) error
	GetProfilesByIDs(ctx context.Context, profileIDs []string) (map[int64]ProfileInfo, error)
	SearchProfiles(ctx context.Context, query string) ([]int64, error)
}

// NewProfileServiceClient создает новый экземпляр клиента.
func NewProfileServiceClient(params ProfileServiceParams) ProfileServiceClient {
	return &httpProfileServiceClient{
		baseURL: params.BaseURL,
		log:     params.Logger,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *httpProfileServiceClient) CreateProfile(ctx context.Context, firstName, lastName string) (int64, error) {
	log := c.log.With(slog.String("service", "profile-service"), slog.String("method", "CreateProfile"))

	log.Info("Отправка запроса на создание профиля")
	reqBody := createProfileRequest{
		FirstName: firstName,
		LastName:  lastName,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		log.Error("Ошибка маршалинга запроса", slog.Any("error", err))
		return 0, fmt.Errorf("ошибка маршалинга запроса к profile-service: %w", err)
	}

	url := c.baseURL + "/api/v1/profile"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Error("Ошибка создания HTTP-запроса", slog.Any("error", err))
		return 0, fmt.Errorf("ошибка создания запроса к profile-service: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if authToken, ok := ctx.Value(contextkeys.AuthTokenKey).(string); ok && authToken != "" {
		req.Header.Set("Authorization", authToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Error("Ошибка выполнения HTTP-запроса", slog.Any("error", err))
		return 0, fmt.Errorf("ошибка при вызове profile-service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			log.Warn("profile-service ответил с ошибкой, и не удалось прочитать тело ответа",
				slog.Int("status_code", resp.StatusCode),
				slog.Any("read_error", readErr),
			)
			return 0, fmt.Errorf("profile-service ответил с ошибкой: статус %d", resp.StatusCode)
		}

		log.Warn("profile-service ответил с неожиданным статусом",
			slog.Int("status_code", resp.StatusCode),
			slog.String("response_body", string(bodyBytes)),
		)
		return 0, fmt.Errorf("profile-service ответил с ошибкой: статус %d", resp.StatusCode)
	}

	var respBody createProfileResponse
	if err := json.NewDecoder(resp.Body).Decode(&respBody); err != nil {
		log.Error("Ошибка декодирования ответа", slog.Any("error", err))
		return 0, fmt.Errorf("ошибка декодирования ответа от profile-service: %w", err)
	}

	return respBody.ID, nil
}

// DeleteProfile отправляет запрос на удаление профиля в profile-service.
func (c *httpProfileServiceClient) DeleteProfile(ctx context.Context, profileID string) error {
	log := c.log.With(slog.String("service", "profile-service"), slog.String("method", "DeleteProfile"), slog.String("profile_id", profileID))

	log.Info("Отправка запроса на удаление профиля (компенсация)")

	url := fmt.Sprintf("%s/api/v1/profile/%s", c.baseURL, profileID)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		log.Error("Ошибка создания HTTP-запроса на удаление", slog.Any("error", err))
		return fmt.Errorf("ошибка создания запроса на удаление профиля: %w", err)
	}
	if authToken, ok := ctx.Value(contextkeys.AuthTokenKey).(string); ok && authToken != "" {
		req.Header.Set("Authorization", authToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Error("Ошибка выполнения HTTP-запроса на удаление", slog.Any("error", err))
		return fmt.Errorf("ошибка при вызове удаления профиля: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Warn("profile-service ответил с ошибкой при удалении",
			slog.Int("status_code", resp.StatusCode),
			slog.String("response_body", string(bodyBytes)),
		)
		return fmt.Errorf("profile-service ответил с ошибкой при удалении: статус %d", resp.StatusCode)
	}

	log.Info("Профиль успешно удален (компенсация завершена)")
	return nil
}

// GetProfilesByIDs запрашивает информацию о нескольких профилях.
func (c *httpProfileServiceClient) GetProfilesByIDs(ctx context.Context, profileIDs []string) (map[int64]ProfileInfo, error) {
	log := c.log.With(slog.String("method", "GetProfilesByIDs"))

	if len(profileIDs) == 0 {
		return make(map[int64]ProfileInfo), nil
	}

	reqBody, err := json.Marshal(GetProfilesRequest{IDs: profileIDs})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal profile request body: %w", err)
	}

	fullURL := c.baseURL + "/api/v1/profiles/batch-get" // Используем batch-get эндпоинт
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fullURL, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create profiles request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	if authToken, ok := ctx.Value(contextkeys.AuthTokenKey).(string); ok && authToken != "" {
		req.Header.Set("Authorization", authToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute profiles request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("profile service returned non-200 status: %d, body: %s", resp.StatusCode, string(bodyBytes))
	}

	var batchResponse BatchProfileResponse
	if err := json.NewDecoder(resp.Body).Decode(&batchResponse); err != nil {
		return nil, fmt.Errorf("failed to decode profiles response: %w", err)
	}

	log.Info("Профили успешно получены", slog.Int("count", len(batchResponse.Profiles)))
	return batchResponse.Profiles, nil
}

// SearchProfiles выполняет поиск профилей по имени/фамилии и возвращает слайс их ID.
func (c *httpProfileServiceClient) SearchProfiles(ctx context.Context, query string) ([]int64, error) {
	log := c.log.With(slog.String("method", "SearchProfiles"), slog.String("query", query))
	log.Info("Отправка запроса на поиск профилей")

	fullURL := c.baseURL + "/api/v1/profiles/search"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		log.Error("Ошибка создания HTTP-запроса", slog.Any("error", err))
		return nil, fmt.Errorf("ошибка создания запроса к profile-service/search: %w", err)
	}

	q := req.URL.Query()
	q.Add("search", query)
	req.URL.RawQuery = q.Encode()

	if authToken, ok := ctx.Value(contextkeys.AuthTokenKey).(string); ok && authToken != "" {
		req.Header.Set("Authorization", authToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		log.Error("Ошибка выполнения HTTP-запроса", slog.Any("error", err))
		return nil, fmt.Errorf("ошибка при вызове profile-service/search: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Warn("profile-service/search ответил с неожиданным статусом",
			slog.Int("status_code", resp.StatusCode),
			slog.String("response_body", string(bodyBytes)),
		)
		return nil, fmt.Errorf("profile-service/search ответил с ошибкой: статус %d", resp.StatusCode)
	}

	var searchResponse SearchProfilesResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResponse); err != nil {
		log.Error("Ошибка декодирования ответа от search", slog.Any("error", err))
		return nil, fmt.Errorf("ошибка декодирования ответа от profile-service/search: %w", err)
	}

	// Если сервис вернул `null` вместо пустого слайса, обрабатываем это.
	if searchResponse.ProfileIDs == nil {
		log.Debug("Поиск в profile-service не дал результатов, возвращен пустой список ID")
		return []int64{}, nil
	}

	log.Info("Поиск в profile-service успешно завершен", slog.Int("found_count", len(searchResponse.ProfileIDs)))
	return searchResponse.ProfileIDs, nil
}
