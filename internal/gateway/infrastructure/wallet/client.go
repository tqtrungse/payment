package wallet

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	domainwallet "github.com/tqtrungse/payment/internal/gateway/domain/wallet"
	"github.com/tqtrungse/payment/internal/gateway/infrastructure/wallet/transform"
	usecasewallet "github.com/tqtrungse/payment/internal/gateway/usecase/wallet"
	walletv1 "github.com/tqtrungse/payment/proto/wallet/v1"
)

// Client implements the outbound ports of the gateway wallet usecases over gRPC.
type Client struct {
	client walletv1.WalletServiceClient
}

func NewClient(client walletv1.WalletServiceClient) *Client {
	return &Client{
		client: client,
	}
}

func (p *Client) CreateWallet(ctx context.Context, params usecasewallet.CreateWalletParams) (uuid.UUID, error) {
	resp, err := p.client.CreateWallet(ctx, &walletv1.CreateWalletRequest{
		Currency: params.Currency,
	})
	if err != nil {
		return uuid.Nil, err
	}

	id, err := uuid.Parse(resp.GetId())
	if err != nil {
		return uuid.Nil, fmt.Errorf("parse wallet id %q: %w", resp.GetId(), err)
	}
	return id, nil
}

func (p *Client) GetWallet(ctx context.Context, params usecasewallet.GetWalletParams) (domainwallet.Info, error) {
	resp, err := p.client.GetWallet(ctx, &walletv1.GetWalletRequest{
		WalletId: params.ID.String(),
	})
	if err != nil {
		return domainwallet.Info{}, err
	}
	return transform.ToDomainWallet(resp.GetWallet())
}

func (p *Client) GetBalance(ctx context.Context, params usecasewallet.GetBalanceParams) (domainwallet.Balance, error) {
	resp, err := p.client.GetBalance(ctx, &walletv1.GetBalanceRequest{
		WalletId: params.ID.String(),
	})
	if err != nil {
		return domainwallet.Balance{}, err
	}
	return transform.ToDomainBalance(resp)
}
