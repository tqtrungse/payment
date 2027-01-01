package account

import (
	"context"

	"github.com/google/uuid"

	accounthttp "github.com/tqtrungse/payment/internal/wallet/endpoint/http/account"
)

type CreateUsecase struct {
	accWriter AccWriter
}

func NewCreateUsecase(accWriter AccWriter) *CreateUsecase {
	return &CreateUsecase{
		accWriter: accWriter,
	}
}

func (p *CreateUsecase) Create(ctx context.Context, arg accounthttp.CreateAccountParams) (uuid.UUID, error) {
	return p.accWriter.CreateAccount(ctx, CreateAccountParams{
		OwnerID:       arg.OwnerID,
		Name:          arg.Name,
		Currency:      arg.Currency,
		NormalBalance: arg.NormalBalance,
	})
}
