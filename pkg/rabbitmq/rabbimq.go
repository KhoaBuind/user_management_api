package rabbitmq

import (
	"context"
	"encoding/json"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/rs/zerolog"
)

type rabbitMQService struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	logger  *zerolog.Logger
}

func NewRabbitMQService(amqpURL string, looger *zerolog.Logger) (RabbitMQService, error) {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		looger.Log().Err(err).Msg("Failed to connect to RabbitMQ")
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		looger.Log().Err(err).Msg("Fail to open a channel")
		return nil, err
	}
	return &rabbitMQService{
		conn:    conn,
		channel: ch,
		logger:  looger,
	}, nil
}

func (r *rabbitMQService) Publish(ctx context.Context, queue string, message any) error {
	_, err := r.channel.QueueDeclare(
		queue,
		true,
		false,
		false,
		false, // no-wait
		nil,
	)
	if err != nil {
		r.logger.Error().Err(err).Msg("Fail to declare a queue")
		return err
	}

	body, err := json.Marshal(message)
	if err != nil {
		r.logger.Error().Err(err).Msg("Fail to marshal message")
		return err
	}

	err = r.channel.PublishWithContext(ctx,
		"",
		queue,
		false,
		false,
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(body),
		})
	if err != nil {
		r.logger.Error().Err(err).Msg("Fail to publish a message")
		return err
	}
	return nil
}

func (r *rabbitMQService) Consume(ctx context.Context, queue string, handler func([]byte) error) error {
	_, err := r.channel.QueueDeclare(
		queue,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		r.logger.Error().Err(err).Msg("Fail to declare a queue")
		return err
	}

	msgs, err := r.channel.Consume(
		queue, // queue
		"",    // consumer
		false, // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,   // args
	)
	if err != nil {
		r.logger.Error().Err(err).Msg("Fail to register a consumer")
		return err
	}
	go func() {
		for {
			select {
			case msg, ok := <-msgs:
				if !ok {
					return
				}
				if err := handler(msg.Body); err != nil {
					msg.Nack(false, false)
				} else {
					msg.Ack(false)
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	return nil
}

func (r *rabbitMQService) Close() error {
	if r.channel != nil {
		if err := r.channel.Close(); err != nil {
			r.logger.Log().Err(err).Msg("Fail to open a channel")
			return err
		}
	}

	if r.conn != nil {
		if err := r.conn.Close(); err != nil {
			r.logger.Log().Err(err).Msg("Fail to close a connection")
			return err
		}
	}
	return nil
}
