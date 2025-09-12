package realtime

import (
	"context"

	"github.com/reangeline/go-financial-chat/internal/app/dto"
)

type StockPublisher interface {
	PublishStockRequest(ctx context.Context, req dto.StockRequestDTO) error
}
