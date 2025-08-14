package services

import (
	"context"
	"log"
	"sync/atomic"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Processor func(ctx context.Context, tenantId string, body []byte) error

type ConsumerService struct {
}

func NewConsumerService() *ConsumerService {
	return &ConsumerService{}
}

func (cs *ConsumerService) StartTenantConsumer(
	ctx context.Context,
	ch *amqp.Channel,
	queueName, consumerTag, tenantId string,
	controlStop <-chan struct{},
	workers *int32,
	process Processor,
) (<-chan struct{}, error) {

	deliveries, err := ch.Consume(queueName, consumerTag, false, false, false, false, nil)
	if err != nil {
		return nil, err
	}

	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		type job struct{ d amqp.Delivery }
		jobs := make(chan job, 1024)

		spawn := func(n int32) []chan struct{} {
			var quits []chan struct{}
			for range n {
				quit := make(chan struct{})
				quits = append(quits, quit)
				go func(q <-chan struct{}) {
					for {
						select {
						case j, ok := <-jobs:
							if !ok {
								return
							}
							if err := process(ctx, tenantId, j.d.Body); err != nil {
								_ = j.d.Nack(false, false)
							} else {
								_ = j.d.Ack(false)
							}
						case <-q:
							return
						}
					}
				}(quit)
			}
			return quits
		}

		current := atomic.LoadInt32(workers)
		quits := spawn(current)

		for {
			select {
			case d, ok := <-deliveries:
				if !ok {
					return
				}
				select {
				case jobs <- job{d: d}:
				case <-controlStop:
					close(jobs)
					for _, q := range quits {
						close(q)
					}
					return
				}
			case <-controlStop:
				close(jobs)
				for _, q := range quits {
					close(q)
				}
				return
			case <-time.After(1 * time.Second):
				desired := atomic.LoadInt32(workers)
				if desired != current {
					for _, q := range quits {
						close(q)
					}
					quits = spawn(desired)
					current = desired
					log.Printf("resized worker pool tenant=%s workers=%d", tenantId, desired)
				}
			}
		}
	}()
	return stopped, nil
}
