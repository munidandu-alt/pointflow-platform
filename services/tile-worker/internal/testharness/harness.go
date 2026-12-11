//go:build integration

// Package testharness starts throwaway Kafka and S3-compatible (MinIO) containers for integration tests
// using testcontainers-go. Run with: go test -tags=integration ./...
package testharness

import (
	"context"
	"net"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/testcontainers/testcontainers-go"
	tckafka "github.com/testcontainers/testcontainers-go/modules/kafka"
	tcminio "github.com/testcontainers/testcontainers-go/modules/minio"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/events"
)

// Images. confluent-local 7.8.x ships Apache Kafka 3.8 (KRaft) and is the image the testcontainers-go
// Kafka module supports. Override either with env vars.
const (
	defaultKafkaImage = "confluentinc/confluent-local:7.8.0"
	defaultMinioImage = "pgsty/minio:RELEASE.2026-08-04T00-00-00Z"
)

const (
	MinioUser     = "minioadmin"
	MinioPassword = "minioadmin"
)

// Env describes running containers.
type Env struct {
	KafkaBrokers []string
	S3Endpoint   string // http://host:port
}

// StartKafka starts Kafka and creates the contract topics. Containers are removed on test cleanup.
func StartKafka(ctx context.Context, t testing.TB) []string {
	t.Helper()
	ctr, err := tckafka.Run(ctx, envOr("TC_KAFKA_IMAGE", defaultKafkaImage), tckafka.WithClusterID("pointflow-it"))
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatalf("start kafka: %v", err)
	}
	brokers, err := ctr.Brokers(ctx)
	if err != nil {
		t.Fatalf("kafka brokers: %v", err)
	}
	createTopics(t, brokers[0])
	return brokers
}

// StartMinio starts MinIO and returns its http endpoint.
func StartMinio(ctx context.Context, t testing.TB) string {
	t.Helper()
	ctr, err := tcminio.Run(ctx, envOr("TC_MINIO_IMAGE", defaultMinioImage),
		tcminio.WithUsername(MinioUser), tcminio.WithPassword(MinioPassword))
	testcontainers.CleanupContainer(t, ctr)
	if err != nil {
		t.Fatalf("start minio: %v", err)
	}
	addr, err := ctr.ConnectionString(ctx)
	if err != nil {
		t.Fatalf("minio address: %v", err)
	}
	return "http://" + addr
}

// Start brings up both Kafka and MinIO.
func Start(ctx context.Context, t testing.TB) Env {
	t.Helper()
	return Env{KafkaBrokers: StartKafka(ctx, t), S3Endpoint: StartMinio(ctx, t)}
}

func createTopics(t testing.TB, broker string) {
	t.Helper()
	conn, err := kafka.Dial("tcp", broker)
	if err != nil {
		t.Fatalf("dial kafka: %v", err)
	}
	defer conn.Close()
	controller, err := conn.Controller()
	if err != nil {
		t.Fatalf("kafka controller: %v", err)
	}
	cc, err := kafka.Dial("tcp", net.JoinHostPort(controller.Host, strconv.Itoa(controller.Port)))
	if err != nil {
		t.Fatalf("dial controller: %v", err)
	}
	defer cc.Close()
	_ = cc.SetDeadline(time.Now().Add(30 * time.Second))
	err = cc.CreateTopics(
		kafka.TopicConfig{Topic: events.TopicSurveyUploaded, NumPartitions: 3, ReplicationFactor: 1},
		kafka.TopicConfig{Topic: events.TopicTileProcessed, NumPartitions: 3, ReplicationFactor: 1},
		kafka.TopicConfig{Topic: events.TopicTileDLQ, NumPartitions: 1, ReplicationFactor: 1},
	)
	if err != nil {
		t.Fatalf("create topics: %v", err)
	}
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
