package clients

import (
	"context"
)

// ProfileClient определяет контракт для клиента, который может получать информацию о профилях.
type ProfileClient interface {
	GetProfilesByIDs(ctx context.Context, profileIDs []int64, authToken string) (map[int64]ProfileInfo, error)
}
