package rabbitmq

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/leductoan3082004/go-sdk/logger"
	"github.com/streadway/amqp"
	"hareta/plugin/pubsub"
)

const RetryLimit = 10

type rabbitMQ struct {
	name       string
	conn       *amqp.Connection
	logger     logger.Logger
	url        string
	initQueues []string
	channel    *amqp.Channel
}

func NewRabbitMQ(name string, q ...string) *rabbitMQ {
	return &rabbitMQ{
		name:       name,
		initQueues: q,
	}
}

func (r *rabbitMQ) GetPrefix() string {
	return r.name
}

func (r *rabbitMQ) Get() interface{} {
	return r
}

func (r *rabbitMQ) Name() string {
	return r.name
}

func (r *rabbitMQ) InitFlags() {
	flag.StringVar(&r.url, r.name+"-url", "amqps://zzxkuiqx:NsgCCzZk3zz3J_0gqvxkNAATnHrJxnQ5@armadillo.rmq.cloudamqp.com/zzxkuiqx", "RabbitMQ URL")
}

func (r *rabbitMQ) Configure() error {
	r.logger = logger.GetCurrent().GetLogger(r.name)

	r.logger.Infoln("Connecting to RabbitMQ service...")
	conn, err := amqp.Dial(r.url)
	if err != nil {
		r.logger.WithSrc().Fatalln(err)
	}

	r.logger.WithSrc().Infoln("Connected to RabbitMQ service.")

	r.channel, err = conn.Channel()
	if err != nil {
		r.logger.WithSrc().Fatalln(err)
	}

	r.logger.WithSrc().Infoln("Starting to initialize queues...")
	for _, q := range r.initQueues {
		_, err = r.channel.QueueDeclare(
			q,     // queue name
			true,  // durable
			false, // auto delete
			false, // exclusive
			false, // no wait
			nil,   // arguments
		)

		if err != nil {
			r.logger.WithSrc().Fatalln(err)
		}
	}
	r.conn = conn
	return nil
}

func (r *rabbitMQ) Reconnect() error {
	r.logger.Infoln("Reconnecting to RabbitMQ service...")
	conn, err := amqp.Dial(r.url)

	if err != nil {
		r.logger.WithSrc().Fatalln(err)
	}
	r.channel, err = conn.Channel()
	if err != nil {
		r.logger.WithSrc().Fatalln(err)
	}
	r.logger.WithSrc().Infoln("Reconnected to RabbitMQ service.")
	r.conn = conn
	return nil
}

func (r *rabbitMQ) Run() error {
	return r.Configure()
}

func (r *rabbitMQ) Stop() <-chan bool {
	c := make(chan bool)
	go func() {
		r.conn.Close()
		r.channel.Close()
		c <- true
	}()
	return c
}

func (r *rabbitMQ) Publish(ctx context.Context, channel string, data *pubsub.Message) error {
	pubChannel, err := r.conn.Channel()
	if err != nil {
		r.logger.Errorln(err)
		return err
	}
	msgData, err := json.Marshal(data.Data())

	if err != nil {
		r.logger.Errorln(err)
		return err
	}

	if err := pubChannel.Publish(
		"",      // exchange
		channel, // routing key
		false,   // mandatory
		false,   // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        msgData,
		}); err != nil {
		r.logger.Errorln(err)
		return err
	}

	pubChannel.Close()

	return nil
}

func (r *rabbitMQ) Subscribe(ctx context.Context, channel string) (ch <-chan *pubsub.Message, close func() error) {

	msgChan := make(chan *pubsub.Message)

	go func() {

		defer func() {
			if r := recover(); r != nil {
				fmt.Println("Recovered in defer", r)
			}
		}()

		sub, err := r.channel.Consume(
			channel, // queue
			"",      // consumer
			false,   // auto ack
			false,   // exclusive
			false,   // no local
			false,   // no wait
			nil,     // arguments
		)
		if err != nil {
			r.logger.WithSrc().Errorln(err)
			return
		}

		for d := range sub {
			msgData := make(map[string]interface{})
			l := make(chan bool)
			_ = json.Unmarshal(d.Body, &msgData)
			appMsg := pubsub.NewMessage(msgData)
			appMsg.SetChannel(channel)
			appMsg.SetAckFunc(func() error {
				l <- true
				return d.Ack(false)
			})
			appMsg.SetNackFunc(func() error {
				l <- true
				return d.Nack(false, true)
			})

			msgChan <- appMsg
			<-l // wait for ack
		}
		r.logger.WithSrc().Infoln("Close channel")
	}()

	return msgChan, r.conn.Close
}
