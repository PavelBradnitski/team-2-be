package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/repository"
	mock_service "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/service/mocks"
	"go.uber.org/mock/gomock"
)

const (
	testSecret = "test-secret"
	testUserID = int64(123)
)

// generateTestToken создает валидный JWT токен для тестов.
func generateTestToken(userID int64, secret string) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour).Unix(),
		"aud":     []string{"user"},
	})
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		panic(fmt.Sprintf("failed to sign token: %v", err))
	}
	return "Bearer " + tokenString
}

// setupTestEnvironment настраивает handler и router для одного теста.
func setupTestEnvironment(t *testing.T) (*gomock.Controller, *mock_service.MockInteractionService, *gin.Engine) {
	gin.SetMode(gin.TestMode)
	ctrl := gomock.NewController(t)

	mockService := mock_service.NewMockInteractionService(ctrl)
	testLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := NewHandler(mockService, testSecret, testLogger)

	router := gin.New()
	handler.RegisterRoutes(router)

	return ctrl, mockService, router
}

func TestHandler_likeDocument(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// --- Test Cases ---
	testCases := []struct {
		name                 string
		docID                string
		setupMock            func(mock *mock_service.MockInteractionService)
		buildRequest         func() *http.Request
		expectedStatusCode   int
		expectedResponseBody string
	}{
		{
			name:  "Success - Like Created",
			docID: "101",
			setupMock: func(mock *mock_service.MockInteractionService) {
				mock.EXPECT().LikeDocument(gomock.Any(), int64(101), testUserID).Return(true, nil)
			},
			buildRequest: func() *http.Request {
				req, _ := http.NewRequest(http.MethodPost, "/api/v1/documents/101/like", nil)
				req.Header.Set("Authorization", generateTestToken(testUserID, testSecret))
				return req
			},
			expectedStatusCode: http.StatusCreated,
		},
		{
			name:  "Success - Like Already Exists (Conflict)",
			docID: "102",
			setupMock: func(mock *mock_service.MockInteractionService) {
				mock.EXPECT().LikeDocument(gomock.Any(), int64(102), testUserID).Return(false, nil)
			},
			buildRequest: func() *http.Request {
				req, _ := http.NewRequest(http.MethodPost, "/api/v1/documents/102/like", nil)
				req.Header.Set("Authorization", generateTestToken(testUserID, testSecret))
				return req
			},
			expectedStatusCode:   http.StatusConflict,
			expectedResponseBody: `{"error":"like already exists"}`,
		},
		{
			name:      "Failure - No Auth Token",
			docID:     "103",
			setupMock: func(mock *mock_service.MockInteractionService) {},
			buildRequest: func() *http.Request {
				req, _ := http.NewRequest(http.MethodPost, "/api/v1/documents/103/like", nil)
				return req
			},
			expectedStatusCode:   http.StatusUnauthorized,
			expectedResponseBody: `{"error":"authorization header is missing"}`,
		},
		{
			name:      "Failure - Invalid Document ID",
			docID:     "abc",
			setupMock: func(mock *mock_service.MockInteractionService) {},
			buildRequest: func() *http.Request {
				req, _ := http.NewRequest(http.MethodPost, "/api/v1/documents/abc/like", nil)
				req.Header.Set("Authorization", generateTestToken(testUserID, testSecret))
				return req
			},
			expectedStatusCode:   http.StatusBadRequest,
			expectedResponseBody: `{"error":"invalid document ID"}`,
		},
		{
			name:  "Failure - Service Error",
			docID: "104",
			setupMock: func(mock *mock_service.MockInteractionService) {
				mock.EXPECT().LikeDocument(gomock.Any(), int64(104), testUserID).Return(false, errors.New("database error"))
			},
			buildRequest: func() *http.Request {
				req, _ := http.NewRequest(http.MethodPost, "/api/v1/documents/104/like", nil)
				req.Header.Set("Authorization", generateTestToken(testUserID, testSecret))
				return req
			},
			expectedStatusCode:   http.StatusInternalServerError,
			expectedResponseBody: `{"error":"failed to process like"}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// --- Setup ---
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := mock_service.NewMockInteractionService(ctrl)
			tc.setupMock(mockService)

			testLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
			handler := NewHandler(mockService, testSecret, testLogger)

			router := gin.New()
			handler.RegisterRoutes(router)

			// --- Execution ---
			recorder := httptest.NewRecorder()
			request := tc.buildRequest()
			router.ServeHTTP(recorder, request)

			// --- Assertions ---
			assert.Equal(t, tc.expectedStatusCode, recorder.Code)
			if tc.expectedResponseBody != "" {
				assert.JSONEq(t, tc.expectedResponseBody, recorder.Body.String())
			}
		})
	}
}

func TestHandler_createComment(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// --- Test Cases ---
	testCases := []struct {
		name                 string
		requestBody          any
		setupMock            func(mock *mock_service.MockInteractionService)
		expectedStatusCode   int
		expectedResponseBody string
	}{
		{
			name:        "Success - Comment Created",
			requestBody: models.CreateCommentRequest{Text: "This is a test comment"},
			setupMock: func(mock *mock_service.MockInteractionService) {
				mock.EXPECT().CreateComment(gomock.Any(), gomock.Any()).Return(int64(99), nil)
			},
			expectedStatusCode:   http.StatusCreated,
			expectedResponseBody: `{"comment_id": 99}`,
		},
		{
			name:               "Failure - Invalid JSON body",
			requestBody:        `{"text": "invalid json"`,
			setupMock:          func(mock *mock_service.MockInteractionService) {},
			expectedStatusCode: http.StatusBadRequest,
		},
		{
			name:               "Failure - Validation Error (e.g., empty text)",
			requestBody:        models.CreateCommentRequest{Text: ""},
			setupMock:          func(mock *mock_service.MockInteractionService) {},
			expectedStatusCode: http.StatusBadRequest,
		},
		{
			name:        "Failure - Service Error",
			requestBody: models.CreateCommentRequest{Text: "This should fail"},
			setupMock: func(mock *mock_service.MockInteractionService) {
				mock.EXPECT().CreateComment(gomock.Any(), gomock.Any()).Return(int64(0), errors.New("db insert failed"))
			},
			expectedStatusCode:   http.StatusInternalServerError,
			expectedResponseBody: `{"error":"failed to create comment"}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockService := mock_service.NewMockInteractionService(ctrl)
			tc.setupMock(mockService)

			testLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
			handler := NewHandler(mockService, testSecret, testLogger)

			router := gin.New()
			handler.RegisterRoutes(router)

			// --- Prepare Request Body ---
			var reqBodyReader io.Reader
			if bodyStr, ok := tc.requestBody.(string); ok {
				reqBodyReader = bytes.NewBufferString(bodyStr)
			} else {
				jsonBody, err := json.Marshal(tc.requestBody)
				require.NoError(t, err)
				reqBodyReader = bytes.NewBuffer(jsonBody)
			}

			req, _ := http.NewRequest(http.MethodPost, "/api/v1/documents/101/comments", reqBodyReader)
			req.Header.Set("Authorization", generateTestToken(testUserID, testSecret))
			req.Header.Set("Content-Type", "application/json")

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			assert.Equal(t, tc.expectedStatusCode, recorder.Code)
			if tc.expectedResponseBody != "" {
				assert.JSONEq(t, tc.expectedResponseBody, recorder.Body.String())
			}
		})
	}
}

func TestHandler_deleteComment(t *testing.T) {
	t.Run("Failure - Comment Not Found", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockService := mock_service.NewMockInteractionService(ctrl)
		mockService.EXPECT().RemoveComment(gomock.Any(), int64(999), testUserID).Return(repository.ErrNotFound)

		testLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
		handler := NewHandler(mockService, testSecret, testLogger)

		router := gin.New()
		handler.RegisterRoutes(router)

		req, _ := http.NewRequest(http.MethodDelete, "/api/v1/comments/999", nil)
		req.Header.Set("Authorization", generateTestToken(testUserID, testSecret))

		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusNotFound, recorder.Code)
		assert.JSONEq(t, `{"error":"comment not found"}`, recorder.Body.String())
	})

	t.Run("Failure - Forbidden", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockService := mock_service.NewMockInteractionService(ctrl)
		mockService.EXPECT().RemoveComment(gomock.Any(), int64(100), testUserID).Return(repository.ErrForbidden)

		testLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
		handler := NewHandler(mockService, testSecret, testLogger)
		router := gin.New()
		handler.RegisterRoutes(router)

		req, _ := http.NewRequest(http.MethodDelete, "/api/v1/comments/100", nil)
		req.Header.Set("Authorization", generateTestToken(testUserID, testSecret))

		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusForbidden, recorder.Code)
		assert.JSONEq(t, `{"error":"you can only delete your own comments"}`, recorder.Body.String())
	})
}

func TestHandler_unlikeDocument(t *testing.T) {
	testCases := []struct {
		name                 string
		docID                string
		setupMock            func(mock *mock_service.MockInteractionService)
		expectedStatusCode   int
		expectedResponseBody string
	}{
		{
			name:  "Success",
			docID: "101",
			setupMock: func(mock *mock_service.MockInteractionService) {
				mock.EXPECT().UnlikeDocument(gomock.Any(), int64(101), testUserID).Return(nil)
			},
			expectedStatusCode: http.StatusOK,
		},
		{
			name:  "Failure - Like Not Found",
			docID: "102",
			setupMock: func(mock *mock_service.MockInteractionService) {
				mock.EXPECT().UnlikeDocument(gomock.Any(), int64(102), testUserID).Return(repository.ErrNotFound)
			},
			expectedStatusCode:   http.StatusNotFound,
			expectedResponseBody: `{"error":"like not found"}`,
		},
		{
			name:  "Failure - Service Error",
			docID: "103",
			setupMock: func(mock *mock_service.MockInteractionService) {
				mock.EXPECT().UnlikeDocument(gomock.Any(), int64(103), testUserID).Return(errors.New("db error"))
			},
			expectedStatusCode:   http.StatusInternalServerError,
			expectedResponseBody: `{"error":"failed to unlike document"}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl, mockService, router := setupTestEnvironment(t)
			defer ctrl.Finish()

			tc.setupMock(mockService)

			req, _ := http.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/documents/%s/like", tc.docID), nil)
			req.Header.Set("Authorization", generateTestToken(testUserID, testSecret))

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			assert.Equal(t, tc.expectedStatusCode, recorder.Code)
			if tc.expectedResponseBody != "" {
				assert.JSONEq(t, tc.expectedResponseBody, recorder.Body.String())
			}
		})
	}
}

func TestHandler_markAsRead(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		ctrl, mockService, router := setupTestEnvironment(t)
		defer ctrl.Finish()

		mockService.EXPECT().MarkAsRead(gomock.Any(), int64(101), testUserID).Return(nil)

		req, _ := http.NewRequest(http.MethodPost, "/api/v1/documents/101/read", nil)
		req.Header.Set("Authorization", generateTestToken(testUserID, testSecret))

		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusOK, recorder.Code)
	})

	t.Run("Failure - Service Error", func(t *testing.T) {
		ctrl, mockService, router := setupTestEnvironment(t)
		defer ctrl.Finish()

		mockService.EXPECT().MarkAsRead(gomock.Any(), int64(102), testUserID).Return(errors.New("db error"))

		req, _ := http.NewRequest(http.MethodPost, "/api/v1/documents/102/read", nil)
		req.Header.Set("Authorization", generateTestToken(testUserID, testSecret))

		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
		assert.JSONEq(t, `{"error":"failed to mark as read"}`, recorder.Body.String())
	})
}

func TestHandler_listComments(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		ctrl, mockService, router := setupTestEnvironment(t)
		defer ctrl.Finish()

		expectedComments := []models.CommentResponse{
			{ID: 1, Text: "First comment", Author: models.AuthorInfo{ID: 456}},
		}
		mockService.EXPECT().ListComments(gomock.Any(), int64(101), 20, 0).Return(expectedComments, nil)

		req, _ := http.NewRequest(http.MethodGet, "/api/v1/documents/101/comments", nil)
		req.Header.Set("Authorization", generateTestToken(testUserID, testSecret))

		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		expectedJSON, _ := json.Marshal(expectedComments)

		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.JSONEq(t, string(expectedJSON), recorder.Body.String())
	})
}

func TestHandler_listReadByUsers(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		ctrl, mockService, router := setupTestEnvironment(t)
		defer ctrl.Finish()

		expectedAuthors := []models.AuthorInfo{
			{ID: 456, FirstName: "Jane", LastName: "Doe"},
		}
		mockService.EXPECT().ListReadByUsers(gomock.Any(), int64(101), 20, 0).Return(expectedAuthors, nil)

		req, _ := http.NewRequest(http.MethodGet, "/api/v1/documents/101/read_by", nil)
		req.Header.Set("Authorization", generateTestToken(testUserID, testSecret))

		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		expectedJSON, _ := json.Marshal(expectedAuthors)
		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.JSONEq(t, string(expectedJSON), recorder.Body.String())
	})
}

// --- Tests for Internal endpoints (/internal) ---

func TestHandler_getInteractionCounts(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		ctrl, mockService, router := setupTestEnvironment(t)
		defer ctrl.Finish()

		expectedCounts := map[int64]models.InteractionCounts{
			101: {DocumentID: 101, LikesCount: 5, CommentsCount: 2},
		}
		mockService.EXPECT().GetCountsForDocuments(gomock.Any(), []int64{101, 102}).Return(expectedCounts, nil)

		req, _ := http.NewRequest(http.MethodGet, "/internal/interactions/counts?doc_ids=101,102", nil)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		expectedJSON, _ := json.Marshal(expectedCounts)
		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.JSONEq(t, string(expectedJSON), recorder.Body.String())
	})

	t.Run("Failure - Missing doc_ids", func(t *testing.T) {
		ctrl, _, router := setupTestEnvironment(t)
		defer ctrl.Finish()

		req, _ := http.NewRequest(http.MethodGet, "/internal/interactions/counts", nil)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusBadRequest, recorder.Code)
		assert.JSONEq(t, `{"error":"query parameter 'doc_ids' is required"}`, recorder.Body.String())
	})
}

func TestHandler_getInteractionData(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		ctrl, mockService, router := setupTestEnvironment(t)
		defer ctrl.Finish()

		expectedData := map[int64]models.InteractionData{
			101: {DocumentID: 101, Likes: 1},
		}
		mockService.EXPECT().GetInteractionData(gomock.Any(), []int64{101}, int64(456)).Return(expectedData, nil)

		req, _ := http.NewRequest(http.MethodGet, "/internal/interactions/data?doc_ids=101&current_user_id=456", nil)
		req.Header.Set("Authorization", generateTestToken(testUserID, testSecret))

		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		expectedJSON, _ := json.Marshal(expectedData)
		assert.Equal(t, http.StatusOK, recorder.Code)
		assert.JSONEq(t, string(expectedJSON), recorder.Body.String())
	})

	t.Run("Failure - Missing Auth Token", func(t *testing.T) {
		ctrl, _, router := setupTestEnvironment(t)
		defer ctrl.Finish()

		req, _ := http.NewRequest(http.MethodGet, "/internal/interactions/data?doc_ids=101&current_user_id=456", nil)

		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)

		assert.Equal(t, http.StatusUnauthorized, recorder.Code)
		assert.JSONEq(t, `{"error":"Authorization token is required for this endpoint"}`, recorder.Body.String())
	})
}
