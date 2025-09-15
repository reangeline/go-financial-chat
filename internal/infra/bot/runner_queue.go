package bot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	contract_bot "github.com/reangeline/go-financial-chat/internal/domain/contract/bot"
	contract_job "github.com/reangeline/go-financial-chat/internal/domain/contract/job"
	contract_queue "github.com/reangeline/go-financial-chat/internal/domain/contract/queue"
)

type QueueRunner struct {
	consumer contract_queue.Consumer
	key      string
	proc     contract_bot.StockCommandProcessor
}

func NewQueueRunner(consumer contract_queue.Consumer, key string, proc contract_bot.StockCommandProcessor) *QueueRunner {
	if key == "" {
		key = contract_job.TopicStockCommand
	}
	return &QueueRunner{consumer: consumer, key: key, proc: proc}
}

func (r *QueueRunner) Start(ctx context.Context) error {
	if r.consumer == nil || r.proc == nil {
		return errors.New("runner not properly initialized")
	}
	return r.consumer.Subscribe(ctx, r.key, func(ctx context.Context, d contract_queue.Delivery) error {
		var job contract_job.StockCommandJob
		if err := json.Unmarshal(d.Body(), &job); err != nil {
			// Payload inválido: nack sem requeue
			_ = d.Nack(ctx, false)
			return fmt.Errorf("invalid payload: %w", err)
		}

		res, err := r.proc.Process(ctx, job)
		switch res {
		case contract_bot.ProcessOK:
			_ = d.Ack(ctx)
			return err
		case contract_bot.ProcessPermanentFailure:
			_ = d.Nack(ctx, false)
			return err
		case contract_bot.ProcessTransientFailure:
			_ = d.Nack(ctx, true)
			return err
		default:
			// fallback: considere transiente
			_ = d.Nack(ctx, true)
			return err
		}
	})
}

func (r *QueueRunner) Stop(ctx context.Context) error {
	// Se o consumer tiver Close, chame-o (pelo tipo concreto ou interface).
	type closer interface{ Close(context.Context) error }
	if c, ok := r.consumer.(closer); ok {
		return c.Close(ctx)
	}
	return nil
}

// Garante que implementa a interface
var _ contract_bot.Runner = (*QueueRunner)(nil)
