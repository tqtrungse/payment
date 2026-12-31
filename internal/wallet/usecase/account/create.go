package account

import (
	"context"

	"github.com/google/uuid"

	httpaccount "github.com/tqtrungse/payment/internal/wallet/endpoint/http/account"
)

type CreateUsecase struct {
	accWriter AccWriter
}

func NewCreateUsecase(accWriter AccWriter) *CreateUsecase {
	return &CreateUsecase{
		accWriter: accWriter,
	}
}

func (p *CreateUsecase) Create(ctx context.Context, in httpaccount.CreateAccountParams) (uuid.UUID, error) {
	return p.accWriter.CreateAccount(ctx, CreateAccountParams{
		OwnerID:       in.OwnerID,
		Name:          in.Name,
		Currency:      in.Currency,
		NormalBalance: in.NormalBalance,
	})
}
