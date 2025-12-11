package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/segmentio/kafka-go"
)

type Event struct {
	Timestamp     string          `json:"timestamp"`
	User          string          `json:"user"`
	EventType     string          `json:"event_type"`
	ServerAddress string          `json:"server_address"`
	Info          json.RawMessage `json:"info"`
}

var (
	users = []string{"admin", "user1", "user2", "user3", "operator", "analyst"}
	
	eventTypes = []string{"CREATE", "UPDATE", "DELETE", "LOGIN", "LOGOUT"}
	
	servers = []string{
		"192.168.1.10:8080",
		"192.168.1.11:8080",
		"192.168.1.12:8080",
		"10.0.0.1:9000",
		"10.0.0.2:9000",
	}
	
	resourceTypes = []string{"document", "user", "order", "product", "payment"}
)

func main() {
	brokers := flag.String("brokers", "localhost:9092", "Kafka brokers (comma-separated)")
	topic := flag.String("topic", "audit-events", "Kafka topic")
	interval := flag.Duration("interval", 1*time.Second, "Interval between events")
	burst := flag.Int("burst", 1, "Number of events per interval")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	logger.Info("starting event producer",
		"brokers", *brokers,
		"topic", *topic,
		"interval", *interval,
		"burst", *burst,
	)

	writer := &kafka.Writer{
		Addr:         kafka.TCP(*brokers),
		Topic:        *topic,
		Balancer:     &kafka.LeastBytes{},
		BatchTimeout: 10 * time.Millisecond,
		RequiredAcks: kafka.RequireOne,
	}
	defer writer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		ticker := time.NewTicker(*interval)
		defer ticker.Stop()

		eventCount := 0
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				for i := 0; i < *burst; i++ {
					event := generateEvent()
					data, err := json.Marshal(event)
					if err != nil {
						logger.Error("failed to marshal event", "error", err)
						continue
					}

					err = writer.WriteMessages(ctx, kafka.Message{
						Key:   []byte(event.User),
						Value: data,
					})
					if err != nil {
						logger.Error("failed to write message", "error", err)
						continue
					}

					eventCount++
					logger.Info("event sent",
						"count", eventCount,
						"user", event.User,
						"type", event.EventType,
						"server", event.ServerAddress,
					)
				}
			}
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down producer...")
	cancel()
	time.Sleep(100 * time.Millisecond)
	logger.Info("producer stopped")
}

func generateEvent() Event {
	eventType := eventTypes[rand.Intn(len(eventTypes))]
	user := users[rand.Intn(len(users))]
	server := servers[rand.Intn(len(servers))]

	var info json.RawMessage

	switch eventType {
	case "CREATE":
		resourceType := resourceTypes[rand.Intn(len(resourceTypes))]
		info = json.RawMessage(fmt.Sprintf(`{
			"resource_type": "%s",
			"resource_id": "%s-%d",
			"data": {"created_by": "%s", "title": "New %s"}
		}`, resourceType, resourceType[:3], rand.Intn(10000), user, resourceType))

	case "UPDATE":
		resourceType := resourceTypes[rand.Intn(len(resourceTypes))]
		info = json.RawMessage(fmt.Sprintf(`{
			"resource_type": "%s",
			"resource_id": "%s-%d",
			"changes": [{"field": "status", "old_value": "draft", "new_value": "published"}]
		}`, resourceType, resourceType[:3], rand.Intn(10000)))

	case "DELETE":
		resourceType := resourceTypes[rand.Intn(len(resourceTypes))]
		info = json.RawMessage(fmt.Sprintf(`{
			"resource_type": "%s",
			"resource_id": "%s-%d",
			"reason": "User requested deletion"
		}`, resourceType, resourceType[:3], rand.Intn(10000)))

	case "LOGIN":
		info = json.RawMessage(fmt.Sprintf(`{
			"success": %t,
			"login": "%s",
			"ip_address": "203.0.113.%d"
		}`, rand.Float32() > 0.1, user, rand.Intn(255)))

	case "LOGOUT":
		info = json.RawMessage(fmt.Sprintf(`{
			"session_id": "sess-%d",
			"session_duration": %d
		}`, rand.Intn(100000), rand.Intn(7200)))
	}

	return Event{
		Timestamp:     time.Now().Format(time.RFC3339Nano),
		User:          user,
		EventType:     eventType,
		ServerAddress: server,
		Info:          info,
	}
}





