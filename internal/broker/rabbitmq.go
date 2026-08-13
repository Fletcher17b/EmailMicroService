package broker

import (
	"context"
	"emailservice/internal"
	"fmt"
	"log/slog"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// RabbitMQ is a Broker implementation backed by a single AMQP connection
// and channel, publishing to a topic exchange keyed by routingKey.
type RabbitMQ struct {
	conn    *amqp.Connection
	Channel *amqp.Channel

	email_queue *amqp.Queue
	exchange    string

	mu     sync.Mutex // guards channel access, amqp channels are not safe for concurrent publish
	closed bool
}

// NewRabbitMQ dials the given AMQP URL, opens a channel, and declares a durable topic exchange with the given name (created if it doesn't exist).
func NewRabbitMQ(url string, exchange string, logger *slog.Logger) (*RabbitMQ, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		logger.Error("broker: failed to connect to rabbitmq: %w", err.Error(), err)
		return nil, err
	}

	channel, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		logger.Error("broker: failed to open channel: %w", err.Error(), err)
		return nil, err
	}

	err = channel.Qos(
		50,
		0,
		false,
	)
	if err != nil {
		_ = conn.Close()
		logger.Error("broker: failed to config channel: %w", err.Error(), err)
		return nil, err
	}

	if err := channel.ExchangeDeclare(
		exchange,
		"topic",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		_ = channel.Close()
		_ = conn.Close()

		errorstring := "broker: failed to declare exchange " + exchange + " : " + err.Error()
		logger.Error(errorstring)

		return nil, err
	}

	if err := channel.Confirm(false); err != nil {
		_ = channel.Close()
		_ = conn.Close()

		errorstring := "broker: failed to put channel in confirm mode: " + err.Error()
		logger.Error(errorstring, err.Error(), err)
		return nil, err
	}

	// name, durable, delete when unused, exclusive, no-wait, arguments
	email_queue, err := channel.QueueDeclare(
		"email_service_queue",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		errorstring := "broker: failed to put channel in confirm mode: " + err.Error()
		logger.Error(errorstring, err.Error(), err)
		return nil, err
	}

	if err := channel.QueueBind(email_queue.Name, "email.#", exchange, false, nil); err != nil {
		_ = channel.Close()
		_ = conn.Close()
		logger.Error("broker: failed to bind user_service_queue", "error", err)
		return nil, err
	}

	return &RabbitMQ{
		conn:        conn,
		Channel:     channel,
		exchange:    exchange,
		email_queue: &email_queue,
	}, nil
}

func (r *RabbitMQ) Publish(
	ctx context.Context,
	routingKey string,
	payload []byte,
	headers map[string]any,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.closed {
		return fmt.Errorf("broker: publish called on closed connection")
	}

	confirms := r.Channel.NotifyPublish(make(chan amqp.Confirmation, 1))

	err := r.Channel.PublishWithContext(
		ctx,
		r.exchange,
		routingKey,
		true,  // mandatory: return the message if it can't be routed
		false, // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
			Headers:      toAMQPTable(headers),
			Body:         payload,
		},
	)
	if err != nil {
		return fmt.Errorf("broker: failed to publish to %q: %w", routingKey, err)
	}

	select {
	case confirm, ok := <-confirms:
		if !ok {
			return fmt.Errorf("broker: confirmation channel closed before ack for %q", routingKey)
		}
		if !confirm.Ack {
			return fmt.Errorf("broker: broker nacked message for %q", routingKey)
		}
		return nil
	case <-ctx.Done():
		return fmt.Errorf("broker: publish to %q cancelled: %w", routingKey, ctx.Err())
	}
}

/*
Basicaly opens a rabbitmq channel exclusive to consuming events,
returns a go channel for the consumed messages and an error if there are any

Kinda Useless function, mostly error checking
*/
func (r *RabbitMQ) Consume() (<-chan amqp.Delivery, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.closed {
		return nil, internal.ErrRMQConnectionClosed
	}

	if r.conn == nil || r.conn.IsClosed() {
		return nil, internal.ErrRMQConnectionClosed
	}

	if r.Channel == nil {
		return nil, internal.ErrRMQChannelNil
	}

	return r.Channel.Consume(
		r.email_queue.Name,
		"",
		false,
		false,
		false,
		false,
		nil,
	)

}

// Close tears down the channel and connection. Safe to call more than once.
func (r *RabbitMQ) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.closed {
		return nil
	}
	r.closed = true

	var chErr, connErr error
	if r.Channel != nil {
		chErr = r.Channel.Close()
	}
	if r.conn != nil {
		connErr = r.conn.Close()
	}

	if chErr != nil {
		return fmt.Errorf("broker: error closing channel: %w", chErr)
	}
	if connErr != nil {
		return fmt.Errorf("broker: error closing connection: %w", connErr)
	}
	return nil
}

func toAMQPTable(headers map[string]any) amqp.Table {
	if len(headers) == 0 {
		return nil
	}
	table := make(amqp.Table, len(headers))
	for k, v := range headers {
		table[k] = v
	}
	return table
}
