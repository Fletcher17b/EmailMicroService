package broker

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Broker interface {
	Publish(
		ctx context.Context,
		routingKey string,
		payload []byte,
		headers map[string]any,
	) error

	Consume(ctx context.Context) (
		<-chan amqp.Delivery,
		error,
	)

	Close() error
}
