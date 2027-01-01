package account

import (
	"context"

	"github.com/google/uuid"
	grpcv1 "github.com/tqtrungse/payment/internal/wallet/endpoint/grpc/v1"
)

type CreateUsecase struct {
	accWriter AccWriter
}

func NewCreateUsecase(accWriter AccWriter) *CreateUsecase {
	return &CreateUsecase{
		accWriter: accWriter,
	}
}

func (p *CreateUsecase) Create(ctx context.Context, arg grpcv1.CreateAccountParams) (uuid.UUID, error) {
	return p.accWriter.CreateAccount(ctx, CreateAccountParams{
		OwnerID:       arg.OwnerID,
		Name:          arg.Name,
		Currency:      arg.Currency,
		NormalBalance: arg.NormalBalance,
	})
}
