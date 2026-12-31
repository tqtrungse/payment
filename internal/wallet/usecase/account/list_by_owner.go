package account

import (
	"context"

	"github.com/google/uuid"

	"github.com/tqtrungse/payment/internal/wallet/domain/account"
)

type ListByOwnerUseCase struct {
	accReader AccReader
}

func NewListByOwnerUsecase(accReader AccReader) *ListByOwnerUseCase {
	return &ListByOwnerUseCase{
		accReader: accReader,
	}
}

func (uc *ListByOwnerUseCase) List(ctx context.Context, ownerID uuid.UUID) ([]account.Info, error) {
	return uc.accReader.ListAccountsByOwner(ctx, ownerID)
}
