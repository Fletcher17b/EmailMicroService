package internal

import (
	"context"
	"emailservice/internal/config"
	"emailservice/internal/data/authmails"
	"emailservice/internal/mailer"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

type WorkerPool struct {
	ch          *amqp091.Channel
	deliveries  <-chan amqp091.Delivery
	mailer      *config.SMTPMailer
	logger      *slog.Logger
	workerCount int
}

func NewWorkerPool(
	ch *amqp091.Channel,
	deliveries <-chan amqp091.Delivery,
	mailer *config.SMTPMailer,
	logger *slog.Logger,
	workerCount int, // e.g. 20 or 30
) *WorkerPool {
	return &WorkerPool{
		ch:          ch,
		deliveries:  deliveries,
		mailer:      mailer,
		logger:      logger,
		workerCount: workerCount,
	}
}

func (wp *WorkerPool) Start(ctx context.Context, istest bool) {
	if err := wp.ch.Qos(wp.workerCount, 0, false); err != nil {
		wp.logger.Error("Failed to set RabbitMQ Qos prefetch count", "error", err)
		return
	}

	var wg sync.WaitGroup

	for i := 1; i <= wp.workerCount; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			wp.worker(ctx, workerID, istest)
		}(i)
	}

	wp.logger.Info("Started email worker pool", "workers", wp.workerCount)

	<-ctx.Done()
	wp.logger.Info("Shutting down worker pool...")

	// Wait for all active SMTP sends to finish before exiting process
	wg.Wait()
	wp.logger.Info("All worker threads exited safely")
}

// Each worker goroutine runs this loop concurrently
func (wp *WorkerPool) worker(ctx context.Context, id int, istest bool) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-wp.deliveries:
			if !ok {
				return
			}
			wp.processDelivery(id, msg, istest)
		}
	}
}

/*
Essentially the task each worker does
*/
func (wp *WorkerPool) processDelivery(workerID int, msg amqp091.Delivery, istest bool) {
	var p authmails.EmailVerificationRequestPayload

	if err := json.Unmarshal(msg.Body, &p); err != nil {
		wp.logger.Error("Malformed payload", "worker_id", workerID, "error", err)
		_ = msg.Nack(false, false)
		return
	}

	if !istest {
		if !p.ExpiresAt.IsZero() && time.Now().After(p.ExpiresAt) {
			wp.logger.Warn("Token expired, skipping send", "worker_id", workerID, "user_id", p.UserID)
			_ = msg.Ack(false)
			return
		}
	}

	//err := mailer.SendVerificationEmail(wp.mailer, p)
	err := mailer.SendVerificationEmailTest(wp.mailer, p)
	if err != nil {
		wp.logger.Error("Failed SMTP send", "worker_id", workerID, "email", p.Email, "error", err)
		_ = msg.Nack(false, true)
		return
	}

	_ = msg.Ack(false)
	wp.logger.Info("Email sent", "worker_id", workerID, "email", p.Email)
}
