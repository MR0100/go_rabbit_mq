package main

import (
	"context"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main(){
	// connect to the rabbitmq
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	failOnError(err, "Failed to connect to RabbitMQ")
	defer conn.Close()

	// create the channel 
	ch, err := conn.Channel()
	failOnError(err, "Failed to open Channel")
	defer ch.Close()

	// create the queue
	q, err := ch.QueueDeclare(
		"hello", 
		false,
		false,
		false,
		false, 
		nil,
	)
	failOnError(err, "Failed to declare a queue")


	ctx, cancel := context.WithTimeout(context.Background(), time.Second* 5)
	defer cancel()

	body:= "Hello, World"
	err = ch.PublishWithContext(ctx, "", q.Name, false, false, amqp.Publishing{
		ContentType: "text/plain",
		Body: []byte(body),
	})
	failOnError(err, "Failed to publish a message")
	log.Printf("[x] sent %s\n", body)
}

func failOnError(err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %v", msg, err)
	}
}