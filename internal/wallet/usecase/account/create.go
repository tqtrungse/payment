package account

import (
	"context"

	"github.com/google/uuid"

	"github.com/tqtrungse/payment/internal/wallet/usecase/port"
)

type createUsecase struct {
	accWriter AccWriter
}

func NewCreateUsecase(accWriter AccWriter) port.AccountCreator {
	return &createUsecase{
		accWriter: accWriter,
	}
}

func (p *createUsecase) Create(ctx context.Context, req port.CreateAccountRequest) (uuid.UUID, error) {
	return p.accWriter.CreateAccount(ctx, req)
}
