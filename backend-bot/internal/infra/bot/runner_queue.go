package bot

import (
	"context"
	"encoding/json"
	"log"

	contract_bot "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/bot"
	contract_job "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/job"
	contract_queue "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/queue"
)

type QueueRunner struct {
	consumer  contract_queue.Consumer
	topic     string
	processor contract_bot.StockCommandProcessor
}

func NewQueueRunner(c contract_queue.Consumer, topic string, p contract_bot.StockCommandProcessor) *QueueRunner {
	return &QueueRunner{
		consumer:  c,
		topic:     topic,
		processor: p,
	}
}

func (r *QueueRunner) Start(ctx context.Context) error {
	deliveries, err := r.consumer.Subscribe(ctx, r.topic)
	if err != nil {
		return err
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case d, ok := <-deliveries:
			if !ok {
				return nil
			}

			log.Printf("[queue] received msg id=%s key=%s headers=%v", d.ID(), d.Key(), d.Headers())

			var job contract_job.StockCommandJob
			if err := json.Unmarshal(d.Body(), &job); err != nil {
				log.Printf("[queue] invalid payload id=%s err=%v", d.ID(), err)
				_ = d.Nack(ctx, false)
				continue
			}

			res, perr := r.processor.Process(ctx, job)

			if perr != nil || res == contract_bot.ProcessTransientFailure {
				log.Printf("[queue] transient failure id=%s err=%v → requeue", d.ID(), perr)
				_ = d.Nack(ctx, true)
				continue
			}

			if err := d.Ack(ctx); err != nil {
				log.Printf("[queue] ack failed id=%s err=%v", d.ID(), err)
			} else {
				log.Printf("[queue] ack ok id=%s", d.ID())
			}
		}
	}
}
