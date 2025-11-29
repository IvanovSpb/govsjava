package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/minio/minio-go/v7"
)

// Структура записи audit-лога
type AuditLogEntry struct {
	Timestamp time.Time   `json:"timestamp"`
	Action    string      `json:"action"`
	UserID    int         `json:"user_id"`
	Metadata  interface{} `json:"metadata,omitempty"`
}

type IntegrationService struct {
	Client *minio.Client
	Bucket string
}

func NewIntegrationService(client *minio.Client, bucket string) *IntegrationService {
	return &IntegrationService{
		Client: client,
		Bucket: bucket,
	}
}

func (s *IntegrationService) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	exists, err := s.Client.BucketExists(ctx, s.Bucket)
	if err != nil {
		return err
	}
	if !exists {
		log.Printf("bucket %s does not exist", s.Bucket)
	}
	return nil
}

// Синхронная запись audit-лога в MinIO
func (s *IntegrationService) WriteAuditLog(ctx context.Context, entry AuditLogEntry) error {
	if s == nil || s.Client == nil {
		return fmt.Errorf("minio client is not initialized")
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("marshal audit log: %w", err)
	}

	// Имя объекта: audit/<год-месяц-день>/<timestamp>_user_<id>.json
	objectName := fmt.Sprintf(
		"audit/%s/%d_user_%d.json",
		entry.Timestamp.Format("2006-01-02"),
		entry.Timestamp.UnixNano(),
		entry.UserID,
	)

	reader := bytes.NewReader(data)
	_, err = s.Client.PutObject(
		ctx,
		s.Bucket,
		objectName,
		reader,
		int64(len(data)),
		minio.PutObjectOptions{
			ContentType: "application/json",
		},
	)
	if err != nil {
		return fmt.Errorf("put object: %w", err)
	}

	return nil
}

// Асинхронная обёртка, чтобы не блокировать основной запрос
func (s *IntegrationService) WriteAuditLogAsync(entry AuditLogEntry) {
	if s == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := s.WriteAuditLog(ctx, entry); err != nil {
			log.Printf("failed to write audit log to minio: %v", err)
		}
	}()
}