package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"time"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/contextkeys"
)

// FileStorageResponse определяет структуру ответа от file-storage-service.
type FileStorageResponse struct {
	FileID string `json:"id"`
}

type FileInfo struct {
	FileName string `json:"file_name"`
	FileSize int64  `json:"file_size"`
	FileURL  string `json:"url"`
}

// FileStorageClient определяет интерфейс для взаимодействия с сервисом хранения файлов.
type FileStorageClient interface {
	UploadFile(ctx context.Context, filename string, file io.Reader) (string, error)
	DeleteFile(ctx context.Context, fileID string) error
	GetFileInfo(ctx context.Context, fileID string) (*FileInfo, error)
}

// httpFileStorageClient - реализация клиента.
type httpFileStorageClient struct {
	client  *http.Client
	baseURL string
}

func NewHTTPFileStorageClient(baseURL string) FileStorageClient {
	return &httpFileStorageClient{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL: baseURL,
	}
}

func (c *httpFileStorageClient) UploadFile(ctx context.Context, filename string, file io.Reader) (string, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition",
		fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename))
	h.Set("Content-Type", "application/pdf")

	part, err := writer.CreatePart(h)
	if err != nil {
		return "", fmt.Errorf("failed to create form part: %w", err)
	}

	if _, err := io.Copy(part, file); err != nil {
		return "", fmt.Errorf("failed to copy file to buffer: %w", err)
	}
	writer.Close()

	uploadURL := c.baseURL + "/api/v1/files"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, body)
	if err != nil {
		return "", fmt.Errorf("failed to create upload request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	if authToken, ok := ctx.Value(contextkeys.AuthTokenKey).(string); ok && authToken != "" {
		req.Header.Set("Authorization", authToken)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to execute upload request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("file storage service returned non-201 status: %d. Body: %s", resp.StatusCode, string(bodyBytes))
	}

	var fsResp FileStorageResponse
	if err := json.NewDecoder(resp.Body).Decode(&fsResp); err != nil {
		return "", fmt.Errorf("failed to decode file storage response: %w", err)
	}

	return fsResp.FileID, nil
}

func (c *httpFileStorageClient) DeleteFile(ctx context.Context, fileID string) error {
	deleteURL := c.baseURL + "/api/v1/files/" + fileID
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, deleteURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create delete request: %w", err)
	}

	if authToken, ok := ctx.Value(contextkeys.AuthTokenKey).(string); ok && authToken != "" {
		req.Header.Set("Authorization", authToken)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute delete request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("file storage service returned non-204 status for deletion: %d", resp.StatusCode)
	}

	return nil
}

func (c *httpFileStorageClient) GetFileInfo(ctx context.Context, fileID string) (*FileInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/v1/files/"+fileID, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create file info request: %w", err)
	}

	if authToken, ok := ctx.Value(contextkeys.AuthTokenKey).(string); ok && authToken != "" {
		req.Header.Set("Authorization", authToken)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}
	defer resp.Body.Close()
	var info FileInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, fmt.Errorf("failed to decode file storage response: %w", err)
	}
	return &info, nil
}
