package service

import (
	"context"
	"igt-manager/internal/domain"
	"log"
)

type ProtocolService struct {
	protocolRepository domain.ProtocolRepository
}

func NewProtocolService(protocolRepository domain.ProtocolRepository) *ProtocolService {
	return &ProtocolService{protocolRepository: protocolRepository}
}

func (s *ProtocolService) FindProtocol(ctx context.Context, protocolType string) (*domain.ProtocolModel, error) {
	return s.protocolRepository.GetProtocol(ctx, protocolType)
}

func (s *ProtocolService) SaveProtocols(ctx context.Context, cloud *domain.ProtocolModel, edge *domain.ProtocolModel) error {

	err := s.saveProtocol(ctx, cloud)

	if err != nil {
		return err
	}

	return s.saveProtocol(ctx, edge)
}

func (s *ProtocolService) saveProtocol(ctx context.Context, protocol *domain.ProtocolModel) error {

	result, err := s.protocolRepository.UpdateProtocol(ctx, protocol)

	if err != nil {
		log.Println(err)
	}

	rows, _ := result.RowsAffected()

	if rows == 0 {
		return s.protocolRepository.InsertProtocol(ctx, protocol)
	}

	return nil
}
