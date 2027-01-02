package v1

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
	"github.com/tqtrungse/payment/internal/wallet/endpoint/grpc/v1/transform"
	"github.com/tqtrungse/payment/internal/wallet/usecase/port"
	walletv1 "github.com/tqtrungse/payment/proto/wallet/v1"
)

func (p *Server) CreateWallet(ctx context.Context, req *walletv1.CreateWalletRequest) (*walletv1.CreateWalletResponse, error) {
	accountID, err := p.accountCreator.Create(ctx, port.CreateAccountRequest{
		OwnerID:       nil,
		Name:          req.GetCurrency() + " wallet",
		Currency:      req.GetCurrency(),
		NormalBalance: direction.Types.Credit,
	})
	if err != nil {
		return nil, err
	}

	return &walletv1.CreateWalletResponse{
		Id: accountID.String(),
	}, nil
}

func (p *Server) GetWallet(ctx context.Context, req *walletv1.GetWalletRequest) (*walletv1.GetWalletResponse, error) {
	id, err := transform.ToUUID(req.GetWalletId())
	if err != nil {
		return nil, err
	}

	account, err := p.accountGetter.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	return &walletv1.GetWalletResponse{
		Wallet: &walletv1.Wallet{
			Id:        account.ID.String(),
			OwnerId:   "",
			Currency:  account.Currency,
			CreatedAt: timestamppb.New(account.CreatedAt),
		},
	}, nil
}

func (p *Server) GetBalance(ctx context.Context, req *walletv1.GetBalanceRequest) (*walletv1.GetBalanceResponse, error) {
	id, err := transform.ToUUID(req.GetWalletId())
	if err != nil {
		return nil, err
	}

	balance, err := p.accountBalanceGetter.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	return &walletv1.GetBalanceResponse{
		WalletId: balance.Id.String(),
		Balance: &walletv1.Money{
			AmountMinor: balance.Balance,
			Currency:    balance.Currency,
		},
	}, nil
}
