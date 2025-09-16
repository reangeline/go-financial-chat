package bot

import (
	"context"
	"encoding/json"

	contract_bot "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/bot"
	contract_job "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/job"
	contract_queue "github.com/reangeline/go-financial-chat/backend-bot/internal/domain/contract/queue"
)

type QueueBotDispatcher struct {
	producer contract_queue.Producer
	key      string // rota/tópico (ex.: contract_job.TopicStockCommand)
}

func NewQueueBotDispatcher(p contract_queue.Producer, key string) contract_bot.BotDispatcher {
	if key == "" {
		key = contract_job.TopicStockCommand
	}
	return &QueueBotDispatcher{producer: p, key: key}
}

func (d *QueueBotDispatcher) EnqueueStockCommand(ctx context.Context, job contract_job.StockCommandJob) error {
	payload, err := json.Marshal(job)
	if err != nil {
		return err
	}
	headers := map[string]string{
		"content-type":  "application/json",
		"x-job-type":    "stock_command",
		"x-correlation": job.OriginalMessageID,
	}
	return d.producer.Publish(ctx, d.key, payload, headers)
}
