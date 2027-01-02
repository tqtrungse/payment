package datastore

import (
	"context"

	"github.com/google/uuid"
	"github.com/tqtrungse/payment/internal/wallet/infrastructure/datastore/transform"

	"github.com/tqtrungse/payment/internal/wallet/domain/account"
	"github.com/tqtrungse/payment/internal/wallet/infrastructure/datastore/sqlgen"
	usecaseaccount "github.com/tqtrungse/payment/internal/wallet/usecase/account"
)

func (p *Querier) CreateAccount(ctx context.Context, arg usecaseaccount.CreateAccountParams) (uuid.UUID, error) {
	normalBalance, err := transform.ToEntryDirection(arg.NormalBalance)
	if err != nil {
		return uuid.Nil, err
	}
	return p.queriesFor(ctx).CreateAccount(ctx, sqlgen.CreateAccountParams{
		OwnerID:       arg.OwnerID,
		Name:          arg.Name,
		Currency:      arg.Currency,
		NormalBalance: normalBalance,
	})
}

func (p *Querier) GetAccountBalance(ctx context.Context, id uuid.UUID) (account.Balance, error) {
	row, err := p.queriesFor(ctx).GetAccountBalance(ctx, id)
	if err != nil {
		return account.Balance{}, err
	}
	return account.Balance{
		Id:       row.ID,
		Currency: row.Currency,
		Balance:  row.Balance,
	}, nil
}

func (p *Querier) BatchGetAccounts(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]account.Info, error) {
	accounts, err := p.queriesFor(ctx).BatchGetAccounts(ctx, ids)
	if err != nil {
		return nil, err
	}

	result := make(map[uuid.UUID]account.Info, len(accounts))
	for _, acc := range accounts {
		result[acc.ID] = account.Info{
			ID:            acc.ID,
			OwnerID:       acc.OwnerID,
			Name:          acc.Name,
			Currency:      acc.Currency,
			NormalBalance: transform.ToDirectionType(acc.NormalBalance),
			CreatedAt:     acc.CreatedAt,
		}
	}
	return result, nil
}
