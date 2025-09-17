package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"

	contract_job "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/job"
	contract_queue "github.com/reangeline/go-financial-chat/backend-chat/internal/domain/contract/queue"
)

type StockCommandPublisher struct {
	base       *RabbitProducer
	routingKey string
}

func NewStockCommandPublisher(base *RabbitProducer, routingKey string) *StockCommandPublisher {
	return &StockCommandPublisher{
		base:       base,
		routingKey: routingKey,
	}
}

func (p *StockCommandPublisher) PublishStockCommand(ctx context.Context, job contract_job.StockCommandJob) error {
	body, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("marshal job: %w", err)
	}

	fmt.Println(job)
	headers := map[string]string{
		"correlation_id": job.OriginalMessageID,
		"ticker":         job.Ticker,
		"created_at":     job.CreatedAtRFC3339,
		"job_id":         job.JobID,
		"room_id":        job.RoomID,
	}
	return p.base.Publish(ctx, p.routingKey, body, headers)
}

func (p *StockCommandPublisher) Close(ctx context.Context) error {
	return p.base.Close(ctx)
}

var _ contract_queue.Producer = (*StockCommandPublisher)(nil)
