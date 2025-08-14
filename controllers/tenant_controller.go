// Package controllers provides HTTP handlers for the tenant management API
// @title Tenant Management API
// @version 1.0
// @description A multi-tenant message processing system with RabbitMQ and PostgreSQL
// @termsOfService https://example.com/terms/
// @contact.name API Support
// @contact.email support@example.com
// @license.name MIT
// @license.url https://opensource.org/licenses/MIT
// @host localhost:8000
// @BasePath /api
package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"

	"sob-test/helpers"
	"sob-test/models"
	"sob-test/services"
)

type TenantController struct {
	AMQPConn      *amqp.Connection
	MsgService    *services.MessageService
	Tenants       *services.TenantManager
	DefaultWorker int32
}

func NewTenantController(conn *amqp.Connection, svc *services.MessageService, tm *services.TenantManager, defWorkers int32) *TenantController {
	return &TenantController{
		AMQPConn:      conn,
		MsgService:    svc,
		Tenants:       tm,
		DefaultWorker: defWorkers,
	}
}

// CreateTenantRequest represents the request body for creating a tenant
type createTenantReq struct {
	Id string `json:"id" binding:"required,uuid" example:"550e8400-e29b-41d4-a716-446655440000"`
}

// CreateTenant creates a new tenant with dedicated message queue and database partition
// @Summary Create a new tenant
// @Description Creates a new tenant with a dedicated RabbitMQ queue and PostgreSQL partition for message processing
// @Tags tenants
// @Accept json
// @Produce json
// @Param tenant body createTenantReq true "Tenant creation request"
// @Success 201 {object} map[string]interface{} "Tenant created successfully"
// @Failure 400 {object} map[string]interface{} "Bad request - invalid input"
// @Failure 409 {object} map[string]interface{} "Conflict - tenant already exists"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /tenants [post]
func (c *TenantController) CreateTenant(ctx *gin.Context) {
	var req createTenantReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	tid, _ := uuid.Parse(req.Id)

	// ensure DB partition
	if err := c.MsgService.EnsurePartition(tid); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create channel & queue
	ch, err := c.AMQPConn.Channel()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	bs := services.NewBrokerService()
	qn, err := bs.EnsureTenantQueue(ch, req.Id)
	if err != nil {
		_ = ch.Close()
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctrl := &models.Control{Stop: make(chan struct{}), Workers: c.DefaultWorker}
	tag := fmt.Sprintf("tenant:%s:%d", req.Id, time.Now().UnixNano())

	processor := func(_ctx context.Context, tenantID string, body []byte) error {
		tu, _ := uuid.Parse(tenantID)
		if err := c.MsgService.InsertMessage(tu, body); err != nil {
			helpers.MessagesProcessed.WithLabelValues(tenantID, "error").Inc()
			return err
		}
		helpers.MessagesProcessed.WithLabelValues(tenantID, "ok").Inc()
		return nil
	}

	cs := services.NewConsumerService()
	stopped, err := cs.StartTenantConsumer(context.Background(), ch, qn, tag, req.Id, ctrl.Stop, &ctrl.Workers, processor)
	if err != nil {
		_ = ch.Close()
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rt := &models.TenantRuntime{ID: req.Id, Control: ctrl, Stopped: make(chan struct{})}
	go func() {
		<-stopped
		_ = ch.Close()
		close(rt.Stopped)
	}()

	if err := c.Tenants.Add(rt); err != nil {
		close(ctrl.Stop)
		ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	ctx.Status(http.StatusCreated)
}

// DeleteTenant removes a tenant and cleans up all associated resources
// @Summary Delete a tenant
// @Description Deletes a tenant and cleans up the associated RabbitMQ queues and stops all workers
// @Tags tenants
// @Param id path string true "Tenant ID (UUID)"
// @Success 204 "No Content - tenant deleted successfully"
// @Failure 404 {object} map[string]interface{} "Not found - tenant does not exist"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /tenants/{id} [delete]
func (c *TenantController) DeleteTenant(ctx *gin.Context) {
	id := ctx.Param("id")
	rt, ok := c.Tenants.Get(id)
	if !ok {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	close(rt.Control.Stop)
	<-rt.Stopped

	// delete queues
	ch, err := c.AMQPConn.Channel()
	if err == nil {
		qn := fmt.Sprintf("tenant_%s_queue", id)
		_, _ = ch.QueueDelete(qn, false, false, false)
		_, _ = ch.QueueDelete(qn+"_dlq", false, false, false)
		_ = ch.Close()
	}

	c.Tenants.Remove(id)
	ctx.Status(http.StatusNoContent)
}

// UpdateConcurrencyRequest represents the request body for updating tenant concurrency
type concurrencyReq struct {
	Workers int32 `json:"workers" binding:"required,min=1,max=512" example:"10"`
}

// UpdateConcurrency updates the number of workers for a tenant
// @Summary Update tenant concurrency
// @Description Updates the number of concurrent workers processing messages for a specific tenant
// @Tags tenants
// @Accept json
// @Param id path string true "Tenant ID (UUID)"
// @Param concurrency body concurrencyReq true "Concurrency update request"
// @Success 204 "No Content - concurrency updated successfully"
// @Failure 400 {object} map[string]interface{} "Bad request - invalid input"
// @Failure 404 {object} map[string]interface{} "Not found - tenant does not exist"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /tenants/{id}/config/concurrency [put]
func (c *TenantController) UpdateConcurrency(ctx *gin.Context) {
	id := ctx.Param("id")
	rt, ok := c.Tenants.Get(id)
	if !ok {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	var req concurrencyReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	atomic.StoreInt32(&rt.Control.Workers, req.Workers)
	ctx.Status(http.StatusNoContent)
}

// ListMessages retrieves paginated messages for a specific tenant
// @Summary List tenant messages
// @Description Retrieves paginated messages for a specific tenant with cursor-based pagination
// @Tags messages
// @Produce json
// @Param tenant_id query string true "Tenant ID (UUID)" example("550e8400-e29b-41d4-a716-446655440000")
// @Param cursor query string false "Pagination cursor for next page"
// @Param limit query int false "Number of messages to retrieve (1-200, default: 50)" minimum(1) maximum(200) default(50)
// @Success 200 {object} map[string]interface{} "List of messages with pagination info"
// @Failure 400 {object} map[string]interface{} "Bad request - invalid tenant_id or parameters"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /messages [get]
func (c *TenantController) ListMessages(ctx *gin.Context) {
	tenantStr := ctx.Query("tenant_id")
	if tenantStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "tenant_id required"})
		return
	}
	tid, err := uuid.Parse(tenantStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid tenant id"})
		return
	}
	cursor := ctx.Query("cursor")
	limit := 50
	if q := ctx.Query("limit"); q != "" {
		fmt.Sscanf(q, "%d", &limit)
		if limit < 1 || limit > 200 {
			limit = 50
		}
	}

	var lastAt time.Time
	var lastID uuid.UUID
	if cursor == "" {
		lastAt = time.Now().UTC().Add(24 * time.Hour)
		lastID = uuid.MustParse("ffffffff-ffff-ffff-ffff-ffffffffffff")
	} else {
		cur, err := helpers.DecodeCursorPagination(cursor)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid cursor"})
			return
		}
		lastAt = cur.LastCreatedAt
		if cur.LastId != "" {
			lastID, _ = uuid.Parse(cur.LastId)
		} else {
			lastID = uuid.MustParse("ffffffff-ffff-ffff-ffff-ffffffffffff")
		}
	}

	msgs, nAt, nID, err := c.MsgService.ListMessages(tid, lastAt, lastID, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	items := make([]gin.H, 0, len(msgs))
	for _, m := range msgs {
		items = append(items, gin.H{"id": m.Id.String(), "payload": json.RawMessage(m.Payload), "created_at": m.CreatedAt})
	}
	resp := gin.H{"data": items}
	if nAt != nil && nID != nil {
		resp["next_cursor"] = helpers.EncodeCursorPagination(
			helpers.CursorPagination{LastCreatedAt: *nAt, LastId: nID.String()},
		)
	}
	ctx.JSON(http.StatusOK, resp)
}
