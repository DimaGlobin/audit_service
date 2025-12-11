package kafka

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"

	"audit_service/internal/domain/models"
	"audit_service/internal/service"
)

type Consumer struct {
	reader  *kafka.Reader
	service *service.EventService
	logger  *slog.Logger
}

type Config struct {
	Brokers []string
	Topic   string
	GroupID string
}

func NewConsumer(cfg Config, eventService *service.EventService, logger *slog.Logger) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		Topic:          cfg.Topic,
		GroupID:        cfg.GroupID,
		MinBytes:       10e3,
		MaxBytes:       10e6,
		MaxWait:        1 * time.Second,
		CommitInterval: 1 * time.Second,
		StartOffset:    kafka.LastOffset,
	})

	return &Consumer{
		reader:  reader,
		service: eventService,
		logger:  logger,
	}
}

func (c *Consumer) Start(ctx context.Context) error {
	c.logger.Info("starting kafka consumer",
		"brokers", c.reader.Config().Brokers,
		"topic", c.reader.Config().Topic,
		"group_id", c.reader.Config().GroupID,
	)

	for {
		select {
		case <-ctx.Done():
			c.logger.Info("stopping kafka consumer")
			return c.reader.Close()
		default:
			msg, err := c.reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return nil
				}
				c.logger.Error("failed to read message", "error", err)
				continue
			}

			c.logger.Debug("received message",
				"topic", msg.Topic,
				"partition", msg.Partition,
				"offset", msg.Offset,
			)

			if err := c.processMessage(ctx, msg.Value); err != nil {
				c.logger.Error("failed to process message",
					"error", err,
					"offset", msg.Offset,
				)
			}
		}
	}
}

func (c *Consumer) processMessage(ctx context.Context, data []byte) error {
	var req models.CreateEventRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return err
	}

	_, err := c.service.CreateEvent(ctx, &req)
	if err != nil {
		return err
	}

	c.logger.Debug("event created from kafka",
		"user", req.User,
		"event_type", req.EventType,
	)

	return nil
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}





