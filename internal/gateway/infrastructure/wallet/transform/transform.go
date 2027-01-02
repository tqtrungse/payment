package transform

import (
	"fmt"

	"github.com/google/uuid"

	domainwallet "github.com/tqtrungse/payment/internal/gateway/domain/wallet"
	walletv1 "github.com/tqtrungse/payment/proto/wallet/v1"
)

func ToDomainWallet(msg *walletv1.Wallet) (domainwallet.Info, error) {
	id, err := uuid.Parse(msg.GetId())
	if err != nil {
		return domainwallet.Info{}, fmt.Errorf("parse wallet id %q: %w", msg.GetId(), err)
	}
	return domainwallet.Info{
		ID:        id,
		OwnerID:   msg.GetOwnerId(),
		Currency:  msg.GetCurrency(),
		CreatedAt: msg.GetCreatedAt().AsTime(),
	}, nil
}

func ToDomainBalance(resp *walletv1.GetBalanceResponse) (domainwallet.Balance, error) {
	walletID, err := uuid.Parse(resp.GetWalletId())
	if err != nil {
		return domainwallet.Balance{}, fmt.Errorf("parse wallet id %q: %w", resp.GetWalletId(), err)
	}
	return domainwallet.Balance{
		WalletID:    walletID,
		AmountMinor: resp.GetBalance().GetAmountMinor(),
		Currency:    resp.GetBalance().GetCurrency(),
	}, nil
}
