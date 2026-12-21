package events

 
import (
	"context"
	"encoding/json"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
)


type OrderCreatedEvent struct {
	OrderID     string  `json:"orderId"`
	UserID      int64   `json:"userId"`
	TotalAmount float64 `json:"totalAmount"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"createdAt"`
}

func StartOrderCreatedConsumer(ctx context.Context, amqpURL string, db *pgxpool.Pool) error {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
			return err
	}
	ch, err  := conn.Channel()
	if err != nil {
			conn.Close()
			return err
	}

	const exchange = "order.events"
	const queueName = "notifications.order.created"
	const routingKey = "order.created"

	if err := ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil); err != nil {
			return err
	}
	q, err := ch.QueueDeclare(queueName,  true, false, false, false, nil)
	if err != nil {
			return err
	}
	if err := ch.QueueBind(q.Name, routingKey, exchange, false, nil); err != nil {
			return err
	}

	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
			return err
	}

	go func() {
		defer ch.Close()
		defer conn.Close()
		for{
			select{
				case <-ctx.Done():
				return 
				case msg, ok := <- msgs:
						if !ok {
									return
						}
						var evt OrderCreatedEvent
						if err := json.Unmarshal(msg.Body, &evt); err != nil {
							log.Printf("invalid orderCreatedEvent payload: %v", err)
								_ = msg.Nack(false, false)
								continue
						}

						_, err := db.Exec(ctx, `
							INSERT INTO notifications (order_id, user_id, channel, message, status)
							VALUES ($1, $2, $3, $4, $5)
						`, evt.OrderID, evt.UserID, "email",
							"Order "+evt.OrderID+" confirmed", "sent")
						if err != nil {
							log.Printf("failed to save notification for order %s: %v", evt.OrderID, err)
							_ = msg.Nack(false, true)
							continue
						}
						log.Printf("Notification recorded for order %s (user %d)", evt.OrderID, evt.UserID)
						_ = msg.Ack(false)
			}
		}
	}()

	return nil
	
	
}