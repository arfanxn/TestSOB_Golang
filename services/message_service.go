package services

import (
	"time"

	"sob-test/database"
	"sob-test/models"

	"github.com/google/uuid"
)

type MessageService struct{}

func NewMessageService() *MessageService { return &MessageService{} }

func (ms *MessageService) EnsurePartition(tenantId uuid.UUID) error {
	// call the stored function created in migrations
	return database.DB.Exec(`SELECT ensure_tenant_partition(?)`, tenantId).Error
}

func (ms *MessageService) InsertMessage(tenantId uuid.UUID, payload []byte) error {
	msg := models.Message{
		TenantId: tenantId,
		Payload:  payload,
	}
	return database.DB.Create(&msg).Error
}

func (ms *MessageService) ListMessages(tenantId uuid.UUID, lastCreatedAt time.Time, lastID uuid.UUID, limit int) ([]models.Message, *time.Time, *uuid.UUID, error) {
	var msgs []models.Message
	if err := database.DB.
		Where("tenant_id = ? AND (created_at, id) < (?, ?)", tenantId, lastCreatedAt, lastID).
		Order("created_at desc, id desc").
		Limit(limit).
		Find(&msgs).Error; err != nil {
		return nil, nil, nil, err
	}
	if len(msgs) == 0 {
		return msgs, nil, nil, nil
	}
	nAt := msgs[len(msgs)-1].CreatedAt
	nID := msgs[len(msgs)-1].Id
	return msgs, &nAt, &nID, nil
}
