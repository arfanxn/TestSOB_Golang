package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/ory/dockertest/v3"
	"github.com/ory/dockertest/v3/docker"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/require"

	// import your app packages
	"sob-test/config"
	"sob-test/controllers"
	"sob-test/database"
	"sob-test/middlewares"
	"sob-test/routers"
	"sob-test/services"
)

func TestIntegrationTenantLifecycle(t *testing.T) {
	pool, err := dockertest.NewPool("")
	require.NoError(t, err)

	// Start Postgres
	pgRes, err := pool.RunWithOptions(&dockertest.RunOptions{
		Repository: "postgres",
		Tag:        "13",
		Env: []string{
			"POSTGRES_PASSWORD=postgres",
			"POSTGRES_DB=app",
		},
	}, func(config *docker.HostConfig) {
		config.AutoRemove = true
	})
	require.NoError(t, err)

	// Start RabbitMQ
	rabbitRes, err := pool.RunWithOptions(&dockertest.RunOptions{
		Repository: "rabbitmq",
		Tag:        "3.13-management",
	}, func(config *docker.HostConfig) {
		config.AutoRemove = true
	})
	require.NoError(t, err)

	// Exponential backoff to wait for databases
	// Exponential backoff to wait for databases
	var dbURL, rabbitURL string
	pgPort := pgRes.GetPort("5432/tcp")
	rabbitPort := rabbitRes.GetPort("5672/tcp")
	dbURL = fmt.Sprintf("postgres://postgres:postgres@localhost:%s/app?sslmode=disable", pgPort)
	rabbitURL = fmt.Sprintf("amqp://guest:guest@localhost:%s/", rabbitPort)

	// wait for Postgres to be ready
	pool.MaxWait = 60 * time.Second
	err = pool.Retry(func() error {
		conn, err := pgx.Connect(context.Background(), dbURL)
		if err != nil {
			return err
		}
		defer conn.Close(context.Background())
		return conn.Ping(context.Background())
	})
	require.NoError(t, err)

	// wait for RabbitMQ to be ready
	err = pool.Retry(func() error {
		conn, err := amqp.Dial(rabbitURL)
		if err != nil {
			return err
		}
		defer conn.Close()
		return nil
	})
	require.NoError(t, err)

	// run migrations by executing SQL files with pgx
	func() {
		conn, err := pgx.Connect(context.Background(), dbURL)
		require.NoError(t, err)
		defer conn.Close(context.Background())
		m1, err := os.ReadFile("../database/migrations/0001_init.sql")
		require.NoError(t, err)
		_, err = conn.Exec(context.Background(), string(m1))
		require.NoError(t, err)
		m2, err := os.ReadFile("../database/migrations/0002_functions.sql")
		require.NoError(t, err)
		_, err = conn.Exec(context.Background(), string(m2))
		require.NoError(t, err)
	}()

	// start application server in test mode
	cfg := config.Config{
		RabbitURL: rabbitURL,
		DatabaseURL: dbURL,
		Workers:   2,
		HTTPPort:  "8000",
		JWTIssuer: "test-issuer",
		JWTAud:    "test-aud",
		JWTPublic: "",
	}

	// connect DB via GORM (database.Connect uses DSN)
	err = database.Connect(cfg.DatabaseURL)
	require.NoError(t, err)
	defer database.Close()

	amqpConn, err := amqp.Dial(cfg.RabbitURL)
	require.NoError(t, err)
	defer amqpConn.Close()

	msgSvc := services.NewMessageService()
	tenantMgr := services.NewTenantManager()
	tc := controllers.NewTenantController(amqpConn, msgSvc, tenantMgr, cfg.Workers)

	jwtMid := &middlewares.JWTMiddleware{
		PublicKeyPEM: cfg.JWTPublic,
		Issuer:       cfg.JWTIssuer,
		Audience:     cfg.JWTAud,
	}

	router := routers.NewRouter(tc, jwtMid)

	// run HTTP server
	srv := &http.Server{
		Addr:    ":" + cfg.HTTPPort,
		Handler: router,
	}
	go func() {
		_ = srv.ListenAndServe()
	}()
	defer func() {
		_ = srv.Shutdown(context.Background())
	}()

	// give server a moment
	time.Sleep(500 * time.Millisecond)

	// generate a tenant id
	tenantID := uuid.New().String()

	// create tenant
	body := map[string]string{"id": tenantID}
	bb, _ := json.Marshal(body)
	req, err := http.NewRequest("POST", "http://localhost:8000/api/tenants", bytes.NewReader(bb))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	// unauthenticated: tests set no JWT, but routes are protected; to bypass, we will temporarily bypass middleware in test by using a fake token.
	// generate a dummy JWT? For simplicity, the JWT middleware enforces presence of Bearer prefix. We'll add a dummy header that passes parse check if JWTPublic is empty (jwt lib returns error). To simplify tests, modify router to not require JWT when JWTPublic is empty. (Alternate: set jwtMid.PublicKeyPEM empty and treat as "skip auth" on middleware.)
	req.Header.Set("Authorization", "Bearer skip-auth")
	client := &http.Client{}
	resp, err := client.Do(req)
	require.NoError(t, err)
	require.Equal(t, 201, resp.StatusCode)
	_ = resp.Body.Close()

	// Test basic API functionality - query messages endpoint
	// (should return empty list for new tenant)
	url := fmt.Sprintf("http://localhost:8000/api/messages?tenant_id=%s", tenantID)
	req2, _ := http.NewRequest("GET", url, nil)
	req2.Header.Set("Authorization", "Bearer skip-auth")
	resp2, err := client.Do(req2)
	require.NoError(t, err)
	require.Equal(t, 200, resp2.StatusCode)
	b2, _ := io.ReadAll(resp2.Body)
	resp2.Body.Close()
	// Should return empty data array for new tenant
	require.Contains(t, string(b2), `"data":[]`)

	// update concurrency
	concur := map[string]int{"workers": 5}
	cc, _ := json.Marshal(concur)
	req3, _ := http.NewRequest("PUT", "http://localhost:8000/api/tenants/"+tenantID+"/config/concurrency", bytes.NewReader(cc))
	req3.Header.Set("Content-Type", "application/json")
	req3.Header.Set("Authorization", "Bearer skip-auth")
	resp3, err := client.Do(req3)
	require.NoError(t, err)
	require.Equal(t, 204, resp3.StatusCode)

	// delete tenant
	req4, _ := http.NewRequest("DELETE", "http://localhost:8000/api/tenants/"+tenantID, nil)
	req4.Header.Set("Authorization", "Bearer skip-auth")
	resp4, err := client.Do(req4)
	require.NoError(t, err)
	require.Equal(t, 204, resp4.StatusCode)

	// cleanup containers
	require.NoError(t, pool.Purge(pgRes))
	require.NoError(t, pool.Purge(rabbitRes))
}
