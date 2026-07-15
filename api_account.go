package bitmart

// GetAccountCurrencies /** Get Currencies
// Parameters:
// - Options.currencies: Currency list (BTC,ETH,BMX)
func (cloudClient *CloudClient) GetAccountCurrencies(options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	return cloudClient.requestWithParams(GET, API_ACCOUNT_CURRENCIES_URL, params, NONE)
}

// GetSpotAccountWallet /** Get Account Balance (KEYED)
// Parameters:
// - Options: currency - currency, .e.g. "BTC", "ETH", "USDT"
func (cloudClient *CloudClient) GetSpotAccountWallet(options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	return cloudClient.requestWithParams(GET, API_ACCOUNT_WALLET_URL, params, KEYED)
}

// GetAccountDepositAddress /** Deposit Address (KEYED)
func (cloudClient *CloudClient) GetAccountDepositAddress(currency string) (*CloudResponse, error) {
	params := NewParams()
	params["currency"] = currency
	return cloudClient.requestWithParams(GET, API_ACCOUNT_DEPOSIT_ADDRESS_URL, params, KEYED)
}

// GetAccountWithdrawCharge /** Withdraw Quota (KEYED)
func (cloudClient *CloudClient) GetAccountWithdrawCharge(currency string) (*CloudResponse, error) {
	params := NewParams()
	params["currency"] = currency
	return cloudClient.requestWithParams(GET, API_ACCOUNT_WITHDRAW_CHARGE_URL, params, KEYED)
}

// WithdrawApply Withdraw Parameters
type WithdrawApply struct {
	Currency string `json:"currency"`
	Amount   string `json:"amount"`

	Destination string `json:"destination"`  // -To Digital Address
	Address     string `json:"address"`      // Withdraw address (only the address added on the official website is supported)
	AddressMemo string `json:"address_memo"` // Address tag(tag Or payment_id Or memo)

	Type     int    `json:"type"`     // Account type 1=CID 2=Email 3=Phone
	Value    string `json:"value"`    // Account
	AreaCode string `json:"areaCode"` // Phone area code, required when account type is phone, e.g.: 61

	SourceAccount string `json:"sourceAccount"` // Withdraw source account -SPOT -FUND (optional; default: fetch balance from spot then fund)
}

// PostAccountWithdrawApply /** Withdraw (SIGNED)
func (cloudClient *CloudClient) PostAccountWithdrawApply(apply WithdrawApply) (*CloudResponse, error) {
	params := NewParams()
	params["currency"] = apply.Currency
	params["amount"] = apply.Amount
	if apply.Destination != "" {
		params["destination"] = apply.Destination
	}
	if apply.Address != "" {
		params["address"] = apply.Address
	}
	if apply.AddressMemo != "" {
		params["address_memo"] = apply.AddressMemo
	}
	if apply.Type != 0 {
		params["type"] = apply.Type
	}
	if apply.Value != "" {
		params["value"] = apply.Value
	}
	if apply.AreaCode != "" {
		params["areaCode"] = apply.AreaCode
	}
	if apply.SourceAccount != "" {
		params["sourceAccount"] = apply.SourceAccount
	}

	return cloudClient.requestWithParams(POST, API_ACCOUNT_WITHDRAW_APPLY_URL, params, SIGNED)
}

// GetAccountDepositAccount get-deposit-account /** Get Default Deposit Account (KEYED)
// No request parameters.
func (cloudClient *CloudClient) GetAccountDepositAccount() (*CloudResponse, error) {
	return cloudClient.requestWithoutParams(GET, API_ACCOUNT_GET_DEPOSIT_ACCOUNT_URL, KEYED)
}

// PostAccountSetDepositAccount set-deposit-account /** Set Deposit Account (SIGNED)
// Parameters:
// - accountType: Deposit account type -SPOT -CONTRACT -FUND
func (cloudClient *CloudClient) PostAccountSetDepositAccount(accountType string) (*CloudResponse, error) {
	params := NewParams()
	params["account_type"] = accountType
	return cloudClient.requestWithParams(POST, API_ACCOUNT_SET_DEPOSIT_ACCOUNT_URL, params, SIGNED)
}

// PostAccountTransfer transfer /** Funding Account Transfer (SIGNED)
// Parameters:
// - currency: Currency (e.g. USDT)
// - amount: Transfer amount
// - transferType: Transfer direction -spot_to_fund -fund_to_spot
func (cloudClient *CloudClient) PostAccountTransfer(currency string, amount string, transferType string) (*CloudResponse, error) {
	params := NewParams()
	params["currency"] = currency
	params["amount"] = amount
	params["type"] = transferType
	return cloudClient.requestWithParams(POST, API_ACCOUNT_TRANSFER_URL, params, SIGNED)
}

// GetUApiKeyAccountInfo account/info /** Get Account Info (KEYED)
// No request parameters.
func (cloudClient *CloudClient) GetUApiKeyAccountInfo() (*CloudResponse, error) {
	return cloudClient.requestWithoutParams(GET, API_UAPI_KEY_ACCOUNT_INFO_URL, KEYED)
}

// GetDepositWithdrawHistory /** Get Deposit And Withdraw History (KEYED)
// Parameters:
// - operationType: type -deposit=deposit -withdraw=withdraw
// - n: Recent N records (value range 1-100)
// - Options: currency - Token symbol, e.g., 'BTC'
// - Options.startTime: Start time, timestamp in ms
// - Options.endTime: End time, timestamp in ms
func (cloudClient *CloudClient) GetDepositWithdrawHistory(operationType string, n int, options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	params["operation_type"] = operationType
	params["N"] = n
	return cloudClient.requestWithParams(GET, API_ACCOUNT_DEPOSIT_WITHDRAW_HISTORY_URL, params, KEYED)
}

// GetDepositWithdrawDetail /** Get A Deposit Or Withdraw Detail (KEYED)
func (cloudClient *CloudClient) GetDepositWithdrawDetail(id string) (*CloudResponse, error) {
	params := NewParams()
	params["id"] = id
	return cloudClient.requestWithParams(GET, API_ACCOUNT_DEPOSIT_WITHDRAW_DETAIL_URL, params, KEYED)
}

// GetMarginAccountDetailsIsolated /** Get Margin Account Details(Isolated) (KEYED)
// Parameters:
// - Options: symbol - Trading pair (e.g. BMX_USDT), no symbol is passed, and all isolated margin assets are returned
func (cloudClient *CloudClient) GetMarginAccountDetailsIsolated(options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	return cloudClient.requestWithParams(GET, API_SPOT_MARGIN_ACCOUNT_ISOLATED_URL, params, KEYED)
}

type MarginAssetTransfer struct {
	Symbol   string `json:"symbol"`
	Currency string `json:"currency"`
	Amount   string `json:"amount"`
	Side     string `json:"side"`
}

// MarginAssetTransfer /** Margin Asset Transfer (SIGNED)
func (cloudClient *CloudClient) MarginAssetTransfer(transfer MarginAssetTransfer) (*CloudResponse, error) {
	params := NewParams()
	params["symbol"] = transfer.Symbol
	params["currency"] = transfer.Currency
	params["amount"] = transfer.Amount
	params["side"] = transfer.Side
	return cloudClient.requestWithParams(POST, API_SPOT_MARGIN_ASSET_TRANSFER_URL, params, SIGNED)
}

// GetBasicFeeRate /** Get Basic Fee Rate (KEYED)
func (cloudClient *CloudClient) GetBasicFeeRate() (*CloudResponse, error) {
	return cloudClient.requestWithoutParams(GET, API_SPOT_USER_FEE_URL, KEYED)
}

// GetActualTradeFeeRate /** Get Actual Trade Fee Rate (KEYED)
func (cloudClient *CloudClient) GetActualTradeFeeRate(symbol string) (*CloudResponse, error) {
	params := NewParams()
	params["symbol"] = symbol
	return cloudClient.requestWithParams(GET, API_SPOT_TRADE_FEE_URL, params, KEYED)
}

// GetAccountWithdrawAddressList withdraw-address-list /** Query Withdraw Address List (KEYED)
func (cloudClient *CloudClient) GetAccountWithdrawAddressList(options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	return cloudClient.requestWithParams(GET, API_ACCOUNT_WITHDRAW_ADDRESS_LIST_URL, params, KEYED)
}
