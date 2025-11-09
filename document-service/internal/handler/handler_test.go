package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-1-auth-definitions/roles"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/service"
	mocks "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/service/mocks"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	gomock "go.uber.org/mock/gomock"
)

func setupTestRouter(t *testing.T, mockService *mocks.MockDocumentServicer) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	authMiddleware := func(c *gin.Context) {
		c.Set("userID", int64(1))
		c.Set("userRole", string(roles.Admin))
		c.Set("logger", logger)
		c.Next()
	}

	handler := NewHandler(mockService, "test_secret", logger)

	// Регистрируем маршруты с тестовым middleware
	router.POST("/api/v1/documents", authMiddleware, handler.createDocument)
	router.GET("/api/v1/documents", authMiddleware, handler.listDocuments)
	router.GET("/api/v1/documents/:id", authMiddleware, handler.getDocumentByID)
	router.DELETE("/api/v1/documents/:id", authMiddleware, handler.deleteDocument)

	return router
}

func TestHandler_getDocumentByID(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	mockService := mocks.NewMockDocumentServicer(mockCtrl)

	router := setupTestRouter(t, mockService)

	testCases := []struct {
		name           string
		docID          string
		mockReturnDoc  *dto.DocumentResponse
		mockReturnErr  error
		expectedStatus int
		expectedBody   string
	}{
		{
			name:  "Success",
			docID: "123",
			mockReturnDoc: &dto.DocumentResponse{
				ID:    123,
				Title: "Test Document",
			},
			mockReturnErr:  nil,
			expectedStatus: http.StatusOK,
			expectedBody:   `"id":123`,
		},
		{
			name:           "Document Not Found",
			docID:          "404",
			mockReturnDoc:  nil,
			mockReturnErr:  repository.ErrDocumentNotFound,
			expectedStatus: http.StatusNotFound,
			expectedBody:   repository.ErrDocumentNotFound.Error(),
		},
		{
			name:           "Forbidden",
			docID:          "403",
			mockReturnDoc:  nil,
			mockReturnErr:  service.ErrForbidden,
			expectedStatus: http.StatusForbidden,
			expectedBody:   service.ErrForbidden.Error(),
		},
		{
			name:           "Invalid ID Format",
			docID:          "abc",
			mockReturnDoc:  nil,
			mockReturnErr:  nil, // Сервис не будет вызван
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "Invalid document ID",
		},
		{
			name:           "Internal Server Error",
			docID:          "500",
			mockReturnDoc:  nil,
			mockReturnErr:  errors.New("some internal error"),
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "Failed to retrieve document details",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// --- Arrange ---
			if tc.mockReturnErr != nil || tc.mockReturnDoc != nil {
				mockService.EXPECT().
					GetDocumentDetails(gomock.Any(), gomock.Any(), gomock.Any()).
					Return(tc.mockReturnDoc, tc.mockReturnErr).
					Times(1)
			}

			w := httptest.NewRecorder()
			req, err := http.NewRequest(http.MethodGet, "/api/v1/documents/"+tc.docID, nil)
			require.NoError(t, err)

			// --- Act ---
			router.ServeHTTP(w, req)

			// --- Assert ---
			assert.Equal(t, tc.expectedStatus, w.Code)

			var responseBody map[string]interface{}
			err = json.Unmarshal(w.Body.Bytes(), &responseBody)
			require.NoError(t, err)

			bodyStr := w.Body.String()
			assert.Contains(t, bodyStr, tc.expectedBody)
		})
	}
}

func TestHandler_listDocuments(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	mockService := mocks.NewMockDocumentServicer(mockCtrl)
	router := setupTestRouter(t, mockService)

	testCases := []struct {
		name           string
		queryParams    url.Values
		mockReturn     *service.ListDocumentsResult
		mockErr        error
		expectedStatus int
		expectedBody   string
	}{
		{
			name:        "Success",
			queryParams: url.Values{"limit": {"10"}},
			mockReturn: &service.ListDocumentsResult{
				Documents:  []dto.DocumentListItemResponse{{ID: 1, Title: "Doc 1"}},
				NextCursor: 1,
				HasMore:    true,
			},
			mockErr:        nil,
			expectedStatus: http.StatusOK,
			expectedBody:   `"nextCursor":1`,
		},
		{
			name:           "Invalid Limit",
			queryParams:    url.Values{"limit": {"abc"}},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "Invalid 'limit' parameter",
		},
		{
			name:           "Service Error",
			queryParams:    url.Values{},
			mockReturn:     nil,
			mockErr:        errors.New("db is down"),
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "Failed to retrieve documents",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.mockReturn != nil || tc.mockErr != nil {
				mockService.EXPECT().
					ListDocuments(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Return(tc.mockReturn, tc.mockErr).
					Times(1)
			}

			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, "/api/v1/documents?"+tc.queryParams.Encode(), nil)
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tc.expectedBody)
		})
	}
}

func TestHandler_deleteDocument(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	mockService := mocks.NewMockDocumentServicer(mockCtrl)
	router := setupTestRouter(t, mockService)

	testCases := []struct {
		name           string
		docID          string
		mockErr        error
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "Success",
			docID:          "123",
			mockErr:        nil,
			expectedStatus: http.StatusNoContent,
			expectedBody:   "",
		},
		{
			name:           "Not Found",
			docID:          "404",
			mockErr:        repository.ErrDocumentNotFound,
			expectedStatus: http.StatusNotFound,
			expectedBody:   repository.ErrDocumentNotFound.Error(),
		},
		{
			name:           "Forbidden",
			docID:          "403",
			mockErr:        service.ErrForbidden,
			expectedStatus: http.StatusForbidden,
			expectedBody:   service.ErrForbidden.Error(),
		},
		{
			name:           "Invalid ID",
			docID:          "abc",
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "Invalid document ID",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.mockErr != nil || tc.expectedStatus == http.StatusNoContent {
				mockService.EXPECT().
					DeleteDocument(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Return(tc.mockErr).
					Times(1)
			}

			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodDelete, "/api/v1/documents/"+tc.docID, nil)
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.expectedStatus, w.Code)
			if tc.expectedBody != "" {
				assert.Contains(t, w.Body.String(), tc.expectedBody)
			}
		})
	}
}

func TestHandler_createDocument(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	mockService := mocks.NewMockDocumentServicer(mockCtrl)
	router := setupTestRouter(t, mockService)

	createMultipartRequest := func(jsonData, fileContent string) (*http.Request, error) {
		body := new(bytes.Buffer)
		writer := multipart.NewWriter(body)

		if jsonData != "" {
			err := writer.WriteField("data", jsonData)
			if err != nil {
				return nil, err
			}
		}

		if fileContent != "" {
			part, err := writer.CreateFormFile("file", "test.pdf")
			if err != nil {
				return nil, err
			}
			_, err = io.WriteString(part, fileContent)
			if err != nil {
				return nil, err
			}
		}

		err := writer.Close()
		if err != nil {
			return nil, err
		}

		req, err := http.NewRequest(http.MethodPost, "/api/v1/documents", body)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())
		return req, nil
	}

	testCases := []struct {
		name           string
		jsonData       string
		fileContent    string
		mockReturnID   int64
		mockErr        error
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "Success",
			jsonData:       `{"title": "Test", "categoryId": 1}`,
			fileContent:    "fake pdf content",
			mockReturnID:   99,
			mockErr:        nil,
			expectedStatus: http.StatusCreated,
			expectedBody:   `"id":99`,
		},
		{
			name:           "Missing File",
			jsonData:       `{"title": "Test", "categoryId": 1}`,
			fileContent:    "",
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "File 'file' is missing",
		},
		{
			name:           "Bad JSON Data",
			jsonData:       `{"title": "Test", "categoryId": 1`,
			fileContent:    "fake pdf content",
			expectedStatus: http.StatusBadRequest,
			expectedBody:   "Invalid JSON",
		},
		{
			name:           "Service Validation Error",
			jsonData:       `{"title": "Test", "categoryId": 999}`,
			fileContent:    "fake pdf content",
			mockErr:        service.ErrCategoryNotFound,
			expectedStatus: http.StatusBadRequest,
			expectedBody:   service.ErrCategoryNotFound.Error(),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.mockReturnID != 0 || tc.mockErr != nil {
				mockService.EXPECT().
					CreateDocument(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
					Return(tc.mockReturnID, tc.mockErr).
					Times(1)
			}

			w := httptest.NewRecorder()
			req, err := createMultipartRequest(tc.jsonData, tc.fileContent)
			require.NoError(t, err)

			router.ServeHTTP(w, req)

			assert.Equal(t, tc.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tc.expectedBody)
		})
	}
}
