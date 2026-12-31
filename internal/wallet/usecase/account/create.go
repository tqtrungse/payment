package account

import (
	"context"

	"github.com/google/uuid"
)

type CreateUsecase struct {
	accWriter AccWriter
}

func NewCreateUsecase(accWriter AccWriter) *CreateUsecase {
	return &CreateUsecase{
		accWriter: accWriter,
	}
}

func (p *CreateUsecase) Create(ctx context.Context, in CreateAccountParams) (uuid.UUID, error) {
	return p.accWriter.CreateAccount(ctx, &in)
}
