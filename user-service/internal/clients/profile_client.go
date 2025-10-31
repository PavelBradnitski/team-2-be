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

// DTO для запроса и ответа от profile-service
type createProfileRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type createProfileResponse struct {
	ID int64 `json:"id"`
}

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

func (c *ProfileServiceClient) CreateProfile(ctx context.Context, firstName, lastName, authToken string) (int64, error) {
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
	req.Header.Set("Authorization", authToken)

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
func (c *ProfileServiceClient) DeleteProfile(ctx context.Context, profileID int64, authToken string) error {
	log := c.log.With(slog.String("service", "profile-service"), slog.String("method", "DeleteProfile"), slog.Int64("profile_id", profileID))

	log.Info("Отправка запроса на удаление профиля (компенсация)")

	// Формируем URL с ID профиля
	url := fmt.Sprintf("%s/api/v1/profile/%d", c.baseURL, profileID)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		log.Error("Ошибка создания HTTP-запроса на удаление", slog.Any("error", err))
		return fmt.Errorf("ошибка создания запроса на удаление профиля: %w", err)
	}
	req.Header.Set("Authorization", authToken)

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
