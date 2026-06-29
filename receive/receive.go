package main

import (
	"log"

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


	msgs, err := 	ch.Consume(
		q.Name, 
		"",
		true,
		false,
		false,
		false,
		nil,
	)
	failOnError(err, "Failed to register a consumer")
	var forever chan struct{}

	go func(){ 
		for d := range msgs{
			log.Printf("Received a Message: %s", d.Body)
		}
	}()
	log.Printf("[*] Waiting for messages. To exit press CTRL+C")

	<-forever
}


func failOnError(err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %v", msg, err)
	}
}