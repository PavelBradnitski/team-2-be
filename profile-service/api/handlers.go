package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"strconv"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/storage"
)

// APIServer - хранит зависимости для обработчиков.
type APIServer struct {
	UserStore   *storage.UserStore
	MinioClient *minio.Client
}

// RegisterProtectedRoutes - регистрирует все защищенные маршруты API.
func (s *APIServer) RegisterProtectedRoutes(mux *http.ServeMux) {
	profileOwnerChain := func(handler http.HandlerFunc) http.Handler {
		return AuthMiddleware(ProfileAccessMiddleware(handler))
	}
	adminOnlyChain := func(handler http.HandlerFunc) http.Handler {
		return AuthMiddleware(RoleMiddleware("admin")(handler))
	}
	authOnlyChain := func(handler http.HandlerFunc) http.Handler {
		return AuthMiddleware(handler)
	}
	mux.Handle("POST /api/v1/profile", adminOnlyChain(s.handleCreateProfile))
	mux.Handle("GET /api/v1/profile/{userId}", profileOwnerChain(s.handleGetProfile))
	mux.Handle("PUT /api/v1/profile/{userId}", profileOwnerChain(s.handleUpdateProfile))
	mux.Handle("POST /api/v1/profile/{userId}/avatar", profileOwnerChain(s.handleUploadAvatar))
	mux.Handle("DELETE /api/v1/profile/{userId}/avatar", profileOwnerChain(s.handleDeleteAvatar))

	mux.Handle("POST /api/v1/profiles", authOnlyChain(s.handleGetProfiles))
}

// POST /api/v1/profile - Создает профиль пользователя.
func (s *APIServer) handleCreateProfile(w http.ResponseWriter, r *http.Request) {
	var req models.CreateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Bad Request: неверный формат JSON")
		return
	}

	// Валидация входных данных.
	if utf8.RuneCountInString(req.FirstName) > 255 || utf8.RuneCountInString(req.FirstName) == 0 {
		RespondWithError(w, http.StatusBadRequest, "Validation Error: Имя не должно быть пустым или превышать 255 символов")
		return
	}
	if utf8.RuneCountInString(req.LastName) > 255 || utf8.RuneCountInString(req.LastName) == 0 {
		RespondWithError(w, http.StatusBadRequest, "Validation Error: Фамилия не должна быть пустой или превышать 255 символов")
		return
	}

	// Вызываем обновленный метод Create, который возвращает только ID.
	newID, err := s.UserStore.Create(req)
	if err != nil {
		log.Printf("Ошибка создания профиля: %v", err)
		RespondWithError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	// Отправляем успешный ответ с новым, сгенерированным ID.
	RespondWithJSON(w, http.StatusCreated, map[string]int64{"id": newID})
}

// getInt64UserID - вспомогательная функция для парсинга ID из URL.
func getInt64UserID(r *http.Request) (int64, error) {
	userIDStr := r.PathValue("userId")
	return strconv.ParseInt(userIDStr, 10, 64)
}

// GET /api/v1/profile/{userId} - Получает профиль пользователя.
func (s *APIServer) handleGetProfile(w http.ResponseWriter, r *http.Request) {
	userID, err := getInt64UserID(r)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Bad Request: ID пользователя должен быть числом")
		return
	}

	user, err := s.UserStore.GetByID(userID)
	if err != nil {
		RespondWithError(w, http.StatusNotFound, err.Error())
		return
	}
	RespondWithJSON(w, http.StatusOK, user)
}

// Определяем структуру для входящего JSON-запроса.
type getProfilesRequest struct {
	IDs []int64 `json:"ids"`
}

// POST /api/v1/profiles - Получает массив профилей по массиву ID.
func (s *APIServer) handleGetProfiles(w http.ResponseWriter, r *http.Request) {
	var req getProfilesRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Bad Request: Неверный формат JSON")
		return
	}

	if len(req.IDs) == 0 {
		RespondWithJSON(w, http.StatusOK, []models.User{})
		return
	}

	users, err := s.UserStore.GetByIDs(req.IDs)
	if err != nil {
		RespondWithError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
		return
	}

	RespondWithJSON(w, http.StatusOK, users)
}

// PUT /api/v1/profile/{userId} - Обновляет профиль пользователя.
func (s *APIServer) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID, err := getInt64UserID(r)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Bad Request: ID пользователя должен быть числом")
		return
	}

	var req models.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Bad Request: неверный формат JSON")
		return
	}

	if err := s.UserStore.Update(userID, req); err != nil {
		log.Printf("Ошибка обновления профиля %d: %v", userID, err)
		RespondWithError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	RespondWithJSON(w, http.StatusOK, map[string]string{"message": "Данные профиля успешно обновлены"})
}

// POST /api/v1/profile/{userId}/avatar - Загружает аватар пользователя.
func (s *APIServer) handleUploadAvatar(w http.ResponseWriter, r *http.Request) {
	userID, err := getInt64UserID(r)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Bad Request: ID пользователя должен быть числом")
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		RespondWithError(w, http.StatusBadRequest, "Файл слишком большой (максимум 10MB)")
		return
	}

	file, handler, err := r.FormFile("avatar")
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Ошибка при чтении файла")
		return
	}
	defer file.Close()

	objectName := fmt.Sprintf("%d-%s-%s", userID, uuid.New().String(), handler.Filename)
	bucketName := os.Getenv("MINIO_BUCKET_NAME")

	_, err = s.MinioClient.PutObject(r.Context(), bucketName, objectName, file, handler.Size, minio.PutObjectOptions{
		ContentType: handler.Header.Get("Content-Type"),
	})
	if err != nil {
		log.Printf("Ошибка загрузки файла в MinIO для %d: %v", userID, err)
		RespondWithError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	avatarURL := fmt.Sprintf("http://%s/%s/%s", os.Getenv("MINIO_ENDPOINT"), bucketName, objectName)
	if err := s.UserStore.UpdateAvatar(userID, avatarURL); err != nil {
		log.Printf("Ошибка обновления аватара в БД для %d: %v", userID, err)
		RespondWithError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	RespondWithJSON(w, http.StatusOK, map[string]string{
		"message":    "Фото профиля успешно обновлено",
		"avatar_url": avatarURL,
	})
}

// DELETE /api/v1/profile/{userId}/avatar - Удаляет аватар пользователя.
func (s *APIServer) handleDeleteAvatar(w http.ResponseWriter, r *http.Request) {
	userID, err := getInt64UserID(r)
	if err != nil {
		RespondWithError(w, http.StatusBadRequest, "Bad Request: ID пользователя должен быть числом")
		return
	}

	user, err := s.UserStore.GetByID(userID)
	if err != nil {
		RespondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	if user.AvatarURL != nil && *user.AvatarURL != "" {
		avatarURL, err := url.Parse(*user.AvatarURL)
		if err == nil {
			objectName := path.Base(avatarURL.Path)
			bucketName := os.Getenv("MINIO_BUCKET_NAME")
			err = s.MinioClient.RemoveObject(r.Context(), bucketName, objectName, minio.RemoveObjectOptions{})
			if err != nil {
				log.Printf("Ошибка удаления объекта из MinIO для %d: %v", userID, err)
			}
		}
	}

	if err := s.UserStore.DeleteAvatar(userID); err != nil {
		log.Printf("Ошибка удаления аватара из БД для %d: %v", userID, err)
		RespondWithError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
