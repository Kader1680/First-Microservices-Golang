package events

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	OrdersExchange  = "orders.events"
	OrdersQueueName = "notifications.order.created"
	OrdersCreatedRK = "orders.created"
)

type OrderCreatedEvent struct {
	ID          int64	  `json:"id"`
	UserID      int64     `json:"user_id"`
	OrderID     uuid.UUID `json:"order_id"`
	TotalAmount float64   `json:"total_amount"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func StartOrderCreatedConsumer(ctx context.Context, amqpURL string, db *pgxpool.Pool) error {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		return err
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return err
	}

	if err := ch.ExchangeDeclare(OrdersExchange, "topic", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	q, err := ch.QueueDeclare(OrdersQueueName, true, false, false, false, nil)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	if err := ch.QueueBind(q.Name, OrdersCreatedRK, OrdersExchange, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return err
	}

	go func() {
		defer func() {
			_ = ch.Close()
			_ = conn.Close()
		}()

		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-msgs:
				if !ok {
					return
				}

				var evt OrderCreatedEvent
				if err := json.Unmarshal(msg.Body, &evt); err != nil {
					log.Printf("invalid OrderCreatedEvent payload: %v", err)
					_ = msg.Nack(false, false)
					continue
				}

				_, err := db.Exec(ctx, `
					INSERT INTO notifications (order_id, user_id, channel, message, status)
					VALUES ($1, $2, $3, $4, $5)
				`, evt.OrderID, evt.UserID, "email", "Order confirmed", "sent")
				if err != nil {
					log.Printf("failed to save notification for order %d: %v", evt.OrderID, err)
					_ = msg.Nack(false, true)
					continue
				}

				log.Printf("Notification recorded for order %d (user %d)", evt.OrderID, evt.UserID)
				_ = msg.Ack(false)
			}
		}
	}()

	return nil
}