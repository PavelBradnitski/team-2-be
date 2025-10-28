package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"unicode/utf8"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/storage"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
)

type APIServer struct {
	UserStore   *storage.UserStore
	MinioClient *minio.Client
}

// Регистрирует маршруты(с JWT)
func (s *APIServer) RegisterProtectedRoutes(mux *http.ServeMux) {
	// Эта цепочка для действий, где пользователь должен быть владельцем профиля
	profileOwnerChain := func(handler http.HandlerFunc) http.Handler {
		return AuthMiddleware(ProfileAccessMiddleware(handler))
	}

	// Эта цепочка для действий, где пользователь должен быть администратором
	adminOnlyChain := func(handler http.HandlerFunc) http.Handler {
		// Сначала проверяем токен, затем проверяем роль
		return AuthMiddleware(RoleMiddleware("Администратор")(handler))
	}

	// Создавать профили может только администратор
	mux.Handle("POST /api/v1/profile", adminOnlyChain(s.handleCreateProfile))

	// Получать/редактировать/менять аватар может только владелец профиля
	mux.Handle("GET /api/v1/profile/{userId}", profileOwnerChain(s.handleGetProfile))
	mux.Handle("PUT /api/v1/profile/{userId}", profileOwnerChain(s.handleUpdateProfile))
	mux.Handle("POST /api/v1/profile/{userId}/avatar", profileOwnerChain(s.handleUploadAvatar))
	mux.Handle("DELETE /api/v1/profile/{userId}/avatar", profileOwnerChain(s.handleDeleteAvatar))
}

// Получаем инфу о профиле
func (s *APIServer) handleGetProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")

	user, err := s.UserStore.GetByID(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// Обновляет имя и фамилию
func (s *APIServer) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")

	var req models.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad Request: неверный формат JSON", http.StatusBadRequest)
		return
	}

	// Проверка на количество символов
	if utf8.RuneCountInString(req.FirstName) > 255 || utf8.RuneCountInString(req.FirstName) == 0 {
		http.Error(w, "Validation Error: Имя не должно быть пустым или превышать 255 символов", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(req.LastName) > 255 || utf8.RuneCountInString(req.LastName) == 0 {
		http.Error(w, "Validation Error: Фамилия не должна быть пустой или превышать 255 символов", http.StatusBadRequest)
		return
	}

	if err := s.UserStore.Update(userID, req); err != nil {
		log.Printf("Ошибка обновления профиля %s: %v", userID, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Данные профиля успешно обновлены"})
}

// Создаём профиль для нового пользователя
func (s *APIServer) handleCreateProfile(w http.ResponseWriter, r *http.Request) {
	var req models.CreateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad Request: неверный формат JSON", http.StatusBadRequest)
		return
	}

	// Проверка на количество символов
	if utf8.RuneCountInString(req.FirstName) > 255 || utf8.RuneCountInString(req.FirstName) == 0 {
		http.Error(w, "Validation Error: Имя не должно быть пустым или превышать 255 символов", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(req.LastName) > 255 || utf8.RuneCountInString(req.LastName) == 0 {
		http.Error(w, "Validation Error: Фамилия не должна быть пустой или превышать 255 символов", http.StatusBadRequest)
		return
	}
	if req.ID == "" {
		http.Error(w, "Validation Error: ID не может быть пустым", http.StatusBadRequest)
		return
	}

	newUser := &models.User{
		ID:        req.ID,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}

	if err := s.UserStore.Create(newUser); err != nil {
		log.Printf("Ошибка создания профиля %s: %v", req.ID, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newUser)
}

// Загрузкf фото MiniO
func (s *APIServer) handleUploadAvatar(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")

	// Ограничиваем размер файла (например, 10MB)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Файл слишком большой", http.StatusBadRequest)
		return
	}

	file, handler, err := r.FormFile("avatar")
	if err != nil {
		http.Error(w, "Ошибка при чтении файла", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Генерируем уникальное имя для файла
	objectName := fmt.Sprintf("%s-%s", uuid.New().String(), handler.Filename)
	bucketName := os.Getenv("MINIO_BUCKET_NAME")

	// Загружаем файл в MinIO
	_, err = s.MinioClient.PutObject(r.Context(), bucketName, objectName, file, handler.Size, minio.PutObjectOptions{
		ContentType: handler.Header.Get("Content-Type"),
	})
	if err != nil {
		log.Printf("Ошибка загрузки файла в MinIO для %s: %v", userID, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Формируем URL для доступа к файлу
	avatarURL := fmt.Sprintf("http://%s/%s/%s", os.Getenv("MINIO_ENDPOINT"), bucketName, objectName)

	// Обновляем URL в базе данных
	if err := s.UserStore.UpdateAvatar(userID, avatarURL); err != nil {
		log.Printf("Ошибка обновления аватара в БД для %s: %v", userID, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message":    "Фото профиля успешно обновлено",
		"avatar_url": avatarURL,
	})
}

// Удаляет фото профиля
func (s *APIServer) handleDeleteAvatar(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")

	// Сначала получаем текущий URL аватара из БД
	user, err := s.UserStore.GetByID(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	// Если аватар есть, удаляем его из MinIO
	if user.AvatarURL != nil && *user.AvatarURL != "" {
		avatarURL, err := url.Parse(*user.AvatarURL)
		if err == nil {
			objectName := path.Base(avatarURL.Path)
			bucketName := os.Getenv("MINIO_BUCKET_NAME")

			err = s.MinioClient.RemoveObject(r.Context(), bucketName, objectName, minio.RemoveObjectOptions{})
			if err != nil {
				log.Printf("Ошибка удаления объекта из MinIO для %s: %v", userID, err)
				// Не возвращаем ошибку клиенту, т.к. главное - очистить ссылку в БД
			}
		}
	}

	// Удаляем ссылку на аватар в БД
	if err := s.UserStore.DeleteAvatar(userID); err != nil {
		log.Printf("Ошибка удаления аватара из БД для %s: %v", userID, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
