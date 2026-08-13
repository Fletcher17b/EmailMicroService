package internal

import "errors"

var (
	ErrRMQConnectionClosed = errors.New("rabbitmq connection is closed")
	ErrRMQChannelNil       = errors.New("rabbitmq channel is nil")
)
