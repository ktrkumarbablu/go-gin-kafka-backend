package queue

import (
	"context"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"ktrkumarbablu/go-gin-kafka-backend/internal/config"
	"ktrkumarbablu/go-gin-kafka-backend/internal/models"
	"ktrkumarbablu/go-gin-kafka-backend/internal/worker"
)

type MemoryQueue struct {
	jobChan       chan *models.Job
	cfg           *config.Config
	processor     *worker.Processor
	ctx           context.Context
	cancel        context.CancelFunc
	wg            sync.WaitGroup
	activeWorkers int32
}

func NewMemoryQueue(cfg *config.Config, processor *worker.Processor) *MemoryQueue {
	ctx, cancel := context.WithCancel(context.Background())
	return &MemoryQueue{
		jobChan:   make(chan *models.Job, 1000),
		cfg:       cfg,
		processor: processor,
		ctx:       ctx,
		cancel:    cancel,
	}
}

func (q *MemoryQueue) Enqueue(ctx context.Context, job *models.Job) error {
	select {
	case q.jobChan <- job:
		return nil
	default:
		// Queue full, maybe error or block? For now block or error?
		// Given we want to process, let's just push.
		q.jobChan <- job
		return nil
	}
}

func (q *MemoryQueue) Start(ctx context.Context) error {
	// Start Min Workers
	for i := 0; i < q.cfg.WorkerPoolMin; i++ {
		q.wg.Add(1)
		go q.workerLoop(false)
	}
	atomic.AddInt32(&q.activeWorkers, int32(q.cfg.WorkerPoolMin))

	// Start Autoscaler
	q.wg.Add(1)
	go q.autoScaler()

	log.Println("Memory Queue started with", q.cfg.WorkerPoolMin, "workers")
	return nil
}

func (q *MemoryQueue) Stop() error {
	q.cancel()
	close(q.jobChan)
	q.wg.Wait()
	log.Println("Memory Queue stopped")
	return nil
}

func (q *MemoryQueue) workerLoop(isTemporary bool) {
	defer q.wg.Done()

	idleTimer := time.NewTimer(5 * time.Second)
	defer idleTimer.Stop()

	for {
		// Reset timer if temporary
		if isTemporary {
			if !idleTimer.Stop() {
				select {
				case <-idleTimer.C:
				default:
				}
			}
			idleTimer.Reset(10 * time.Second)
		}

		select {
		case <-q.ctx.Done():
			return
		case job, ok := <-q.jobChan:
			if !ok {
				return
			}
			q.processor.Process(q.ctx, job)
		case <-idleTimer.C:
			if isTemporary {
				atomic.AddInt32(&q.activeWorkers, -1)
				log.Println("Scaling down worker")
				return
			}
		}
	}
}

func (q *MemoryQueue) autoScaler() {
	defer q.wg.Done()
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-q.ctx.Done():
			return
		case <-ticker.C:
			currentJobs := len(q.jobChan)
			max := q.cfg.WorkerPoolMax
			min := q.cfg.WorkerPoolMin
			currentWorkers := int(atomic.LoadInt32(&q.activeWorkers))

			// Simple scaling logic: if > 10 jobs pending and workers < Max, add worker
			if currentJobs > 5 && currentWorkers < max {
				q.wg.Add(1)
				atomic.AddInt32(&q.activeWorkers, 1)
				go q.workerLoop(true)
				log.Printf("Scaling up: Jobs: %d, Workers: %d", currentJobs, currentWorkers+1)
			}

			// If very low load, we rely on workerLoop timeout to scale down.
			// Just ensure we don't go below min (handled by workerLoop bool)

			// Optional: Sanity check to maintain Min workers if something crashed (unlikely here)
			if currentWorkers < min {
				diff := min - currentWorkers
				for i := 0; i < diff; i++ {
					q.wg.Add(1)
					atomic.AddInt32(&q.activeWorkers, 1)
					go q.workerLoop(false)
				}
			}
		}
	}
}
