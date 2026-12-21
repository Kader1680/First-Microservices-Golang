package events

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/puddle/v2"
	amqp "github.com/rabbitmq/amqp091-go"
)
const (
	OrdersExchange = "orders.events"
	OrdersCreatedKey = "orders.created"
	OrderCrearedTask = "noitications.order.created"
)
type OrderCreatedEvent struct {
	ID          uuid.UUID  `json:"id"`
	UserID      int64  `json:"user_id"`
	OrderID     int64 `json:"order_id"`
    TotalAmount float64 `json:"total_amount"`
	Status      string  `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
}

type Publisher struct {
	conn *amqp.Connection
	ch   *amqp.Channel
}

// constructor that establishes a connection to RabbitMQ
// with newPublisher you open pipe and never pushes any data 

func NewPublisher(amqURL string)(*Publisher, error){
	// open TCP connection Live long to RabbitMQ with URL amqp://guest:guest@localhost:5672/ 
	conn, err := amqp.Dial(amqURL)
	if err != nil {
			return nil, err
	}

	// create new Virtual Channel inside the tcp connection • n RabbitMQ, you never publish messages directly over the connection; all actual work (declaring exchanges, publishing, consuming) happens inside a Channel.
	// 
	// 
	ch,err := conn.Channel()
	if err != nil {
			conn.Close()
			return nil, err
	}

	if err :=  ch.ExchangeDeclare(
		OrdersExchange, 
		"topics",
		true, // durable
		false, // auto-deleted
		false, // internal
		false, // no-wait
		nil, // : No extra AMQP header arguments
	); err  != nil  {
		ch.Close()
		conn.Close()
		return nil, err
	}



	// hands back a ready-to-use publisher holding both the TCP connection and the AMQP channel.
	return &Publisher{ 
		conn: conn,
		ch: ch,
	}, nil
}




func (p *Publisher) Close() {
	if p == nil {
		return
	}
	if p.ch != nil {
		_ = p.ch.Close()
	}
	if p.conn != nil {
		_ = p.conn.Close()
	}
}

// Send Event (OrderCreatedEvent) from Order Service to rabbitMQ trought this function 

func (p *Publisher) PublishOrderCreated(ctx context.Context, event OrderCreatedEvent) error{
	// serialize the Json to bytes
	body, err := json.Marshal(evt)
		if err != nil {
			return err
	}
	pubCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return p.ch.PublishWithContext(
		pubCtx, 
		OrdersExchange, 
		OrdersCreatedKey, 
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			DeliveryMode: amqp.Persistent,
			Timestamp: time.Time.UTC(),
			Body: body,
		}
	)
}


