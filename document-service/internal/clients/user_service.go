package clients

import "context"

type UserInfo struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type UserClient interface {
	GetUsersInfo(ctx context.Context, userIDs []int64) (map[int64]UserInfo, error)
}

// MockUserClient - заглушка, пока user-service не готов.
type MockUserClient struct{}

func NewMockUserClient(baseURL string) UserClient {
	return &MockUserClient{}
}

func (c *MockUserClient) GetUsersInfo(ctx context.Context, userIDs []int64) (map[int64]UserInfo, error) {
	// Возвращаем заглушки
	result := make(map[int64]UserInfo, len(userIDs))
	for _, id := range userIDs {
		result[id] = UserInfo{
			ID:   id,
			Name: "Unknown User", // Заглушка
		}
	}
	return result, nil
}
