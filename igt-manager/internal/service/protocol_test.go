package service

import (
	"context"
	"database/sql"
	"errors"
	"igt-manager/internal/domain"
	"testing"
)

type MockProtocolRepository struct {
	GetProtocolFn    func(ctx context.Context, protocolType string) (*domain.ProtocolModel, error)
	InsertProtocolFn func(ctx context.Context, protocol *domain.ProtocolModel) error
	UpdateProtocolFn func(ctx context.Context, protocol *domain.ProtocolModel) (sql.Result, error)
}

func (m *MockProtocolRepository) GetProtocol(ctx context.Context, protocolType string) (*domain.ProtocolModel, error) {

	if m.GetProtocolFn != nil {
		return m.GetProtocolFn(ctx, protocolType)
	}

	return nil, errors.New("GetProtocolFn not implemented")
}

func (m *MockProtocolRepository) InsertProtocol(ctx context.Context, protocol *domain.ProtocolModel) error {

	if m.InsertProtocolFn != nil {
		return m.InsertProtocolFn(ctx, protocol)
	}

	return errors.New("InsertProtocolFn not implemented")
}

func (m *MockProtocolRepository) UpdateProtocol(ctx context.Context, protocol *domain.ProtocolModel) (sql.Result, error) {

	if m.UpdateProtocolFn != nil {
		return m.UpdateProtocolFn(ctx, protocol)
	}

	return nil, errors.New("UpdateProtocolFn not implemented")
}

func TestLoginService_FindProtocol(t *testing.T) {

	ctx := context.Background()

	t.Run("success - protocol found", func(t *testing.T) {

		mockRepo := &MockProtocolRepository{
			GetProtocolFn: func(ctx context.Context, protocolType string) (*domain.ProtocolModel, error) {
				return &domain.ProtocolModel{ID: 1, Type: "MQTT"}, nil
			},
		}

		service := NewProtocolService(mockRepo)

		protocol, err := service.FindProtocol(ctx, "MQTT")

		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if protocol == nil {
			t.Fatalf("expected protocol, got nil")
		}
	})

	t.Run("failure - protocol not found", func(t *testing.T) {

		mockRepo := &MockProtocolRepository{
			GetProtocolFn: func(ctx context.Context, protocolType string) (*domain.ProtocolModel, error) {
				return nil, errors.New("Protocol not found")
			},
		}

		service := NewProtocolService(mockRepo)

		protocol, err := service.FindProtocol(ctx, "MQTT")

		if err == nil {
			t.Fatalf("expected error, got no error")
		}

		if protocol != nil {
			t.Fatalf("expected nil, got protocol")
		}
	})
}

// TODO Implement SaveProtocols unit test
