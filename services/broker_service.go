package services

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

type BrokerService struct {
}

func NewBrokerService() *BrokerService {
	return &BrokerService{}
}

func (bs *BrokerService) EnsureTenantQueue(ch *amqp.Channel, tenantID string) (string, error) {
	qn := fmt.Sprintf("tenant_%s_queue", tenantID)
	dlq := qn + "_dlq"

	// create DLQ
	if _, err := ch.QueueDeclare(dlq, true, false, false, false, nil); err != nil {
		return "", err
	}

	args := amqp.Table{
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": dlq,
	}
	if _, err := ch.QueueDeclare(qn, true, false, false, false, args); err != nil {
		return "", err
	}

	return qn, nil
}
