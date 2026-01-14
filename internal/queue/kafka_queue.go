package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"ktrkumarbablu/go-gin-kafka-backend/internal/config"
	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
	"ktrkumarbablu/go-gin-kafka-backend/internal/worker"

	"github.com/segmentio/kafka-go"
)

type KafkaQueue struct {
	writer    *kafka.Writer
	reader    *kafka.Reader
	cfg       *config.Config
	processor *worker.Processor
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
}

func NewKafkaQueue(cfg *config.Config, processor *worker.Processor) *KafkaQueue {
	ctx, cancel := context.WithCancel(context.Background())

	// Create Writer
	w := &kafka.Writer{
		Addr:     kafka.TCP(cfg.KafkaBrokers...),
		Topic:    cfg.KafkaTopic,
		Balancer: &kafka.LeastBytes{},
	}

	// Create Reader
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.KafkaBrokers,
		Topic:    cfg.KafkaTopic,
		GroupID:  "job-worker-group",
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})

	return &KafkaQueue{
		writer:    w,
		reader:    r,
		cfg:       cfg,
		processor: processor,
		ctx:       ctx,
		cancel:    cancel,
	}
}

func (q *KafkaQueue) Enqueue(ctx context.Context, job *models.Job) error {
	payload, err := json.Marshal(job)
	if err != nil {
		return err
	}

	err = q.writer.WriteMessages(ctx,
		kafka.Message{
			Key:   []byte(fmt.Sprintf("%d", job.ID)),
			Value: payload,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to write message to kafka: %w", err)
	}
	return nil
}

func (q *KafkaQueue) Start(ctx context.Context) error {
	q.wg.Add(1)
	go q.consumerLoop()
	log.Println("Kafka Queue started")
	return nil
}

func (q *KafkaQueue) Stop() error {
	q.cancel()

	if err := q.writer.Close(); err != nil {
		log.Println("failed to close writer:", err)
	}
	if err := q.reader.Close(); err != nil {
		log.Println("failed to close reader:", err)
	}

	q.wg.Wait()
	log.Println("Kafka Queue stopped")
	return nil
}

func (q *KafkaQueue) consumerLoop() {
	defer q.wg.Done()

	for {
		select {
		case <-q.ctx.Done():
			return
		default:
			// ReadMessage blocks
			m, err := q.reader.ReadMessage(q.ctx)
			if err != nil {
				// if context cancelled, loop ends
				continue
			}

			var job models.Job
			if err := json.Unmarshal(m.Value, &job); err != nil {
				log.Printf("Failed to unmarshal job: %v", err)
				continue
			}

			// Process job
			// Note: The job struct from Kafka might not have latest state from DB,
			// but has ID. Processor should use ID to operate or use payload.
			// We pass the job struct as is.
			q.processor.Process(q.ctx, &job)
		}
	}
}
