package datastore

import (
	"context"

	"github.com/google/uuid"

	"github.com/tqtrungse/payment/internal/wallet/domain/account"
	accountusecase "github.com/tqtrungse/payment/internal/wallet/usecase/account"
)

func (p *Endpoint) CreateAccount(ctx context.Context, params *accountusecase.CreateAccountParams) (uuid.UUID, error) {
	normalBalance, err := toEntryDirection(params.NormalBalance)
	if err != nil {
		return uuid.Nil, err
	}
	return p.queriesFor(ctx).CreateAccount(ctx, CreateAccountParams{
		OwnerID:       params.OwnerID,
		Name:          params.Name,
		Currency:      params.Currency,
		NormalBalance: normalBalance,
	})
}

func (p *Endpoint) GetAccountBalance(ctx context.Context, id uuid.UUID) (accountusecase.GetAccountBalanceResponse, error) {
	row, err := p.queriesFor(ctx).GetAccountBalance(ctx, id)
	if err != nil {
		return accountusecase.GetAccountBalanceResponse{}, err
	}
	return accountusecase.GetAccountBalanceResponse{
		Id:       row.ID,
		Name:     row.Name,
		Currency: row.Currency,
		Balance:  row.Balance,
	}, nil
}

func (p *Endpoint) BatchGetAccounts(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]account.Info, error) {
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
			NormalBalance: toDirectionType(acc.NormalBalance),
			CreatedAt:     acc.CreatedAt,
		}
	}
	return result, nil
}

func (p *Endpoint) ListAccountsByOwner(ctx context.Context, ownerID uuid.UUID) ([]account.Info, error) {
	accounts, err := p.queriesFor(ctx).ListAccountsByOwner(ctx, ownerID)
	if err != nil {
		return nil, err
	}

	ret := make([]account.Info, len(accounts))
	for i, acc := range accounts {
		ret[i] = account.Info{
			ID:            acc.ID,
			OwnerID:       &ownerID,
			Name:          acc.Name,
			Currency:      acc.Currency,
			NormalBalance: toDirectionType(acc.NormalBalance),
			CreatedAt:     acc.CreatedAt,
		}
	}
	return ret, nil
}
