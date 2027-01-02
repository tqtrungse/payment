package v1

//easyjson:json
type CreateWalletRequest struct {
	Currency string `json:"currency"`
}

//easyjson:json
type CreateWalletResponse struct {
	ID string `json:"id"`
}

//easyjson:json
type GetWalletResponse struct {
	ID        string `json:"id"`
	OwnerID   string `json:"owner_id"`
	Currency  string `json:"currency"`
	CreatedAt string `json:"created_at"`
}

//easyjson:json
type MoneyResponse struct {
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
}

//easyjson:json
type GetBalanceResponse struct {
	WalletID string        `json:"wallet_id"`
	Balance  MoneyResponse `json:"balance"`
}
