package db

import (
	"github.com/rabbitmq/amqp091-go"

	"github.com/valeai/multitenant-auth-service/internal/config"
)

func ConnectRabbitMQ(cfg *config.Config) (*amqp091.Connection, error) {
	return amqp091.Dial(cfg.RabbitMQURL)
}