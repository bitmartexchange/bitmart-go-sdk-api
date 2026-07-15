package bitmart

// contracts

// GetContractDetails details /** Get Contract Details
func (cloudClient *CloudClient) GetContractDetails(contractSymbol string) (*CloudResponse, error) {
	params := NewParams()
	params["symbol"] = contractSymbol
	return cloudClient.requestWithParams(GET, API_CONTRACT_DETAILS_URL, params, NONE)
}

// GetContractDepth depth /** Get Market Depth
func (cloudClient *CloudClient) GetContractDepth(contractSymbol string) (*CloudResponse, error) {
	params := NewParams()
	params["symbol"] = contractSymbol
	return cloudClient.requestWithParams(GET, API_CONTRACT_DEPTH_URL, params, NONE)
}

// GetContractOpenInterest open-interest /** Get Futures Open Interest
func (cloudClient *CloudClient) GetContractOpenInterest(contractSymbol string) (*CloudResponse, error) {
	params := NewParams()
	params["symbol"] = contractSymbol
	return cloudClient.requestWithParams(GET, API_CONTRACT_OPEN_INTEREST_URL, params, NONE)
}

// GetContractFundingRate funding-rate /** Get Current Funding Rate
func (cloudClient *CloudClient) GetContractFundingRate(contractSymbol string) (*CloudResponse, error) {
	params := NewParams()
	params["symbol"] = contractSymbol
	return cloudClient.requestWithParams(GET, API_CONTRACT_FUNDING_RATE_URL, params, NONE)
}

// GetContractFundingRateHistory funding-rate-history /** Get Funding Rate History
func (cloudClient *CloudClient) GetContractFundingRateHistory(contractSymbol string, limit int) (*CloudResponse, error) {
	params := NewParams()
	params["symbol"] = contractSymbol
	params["limit"] = limit
	return cloudClient.requestWithParams(GET, API_CONTRACT_FUNDING_RATE_HISTORY_URL, params, NONE)
}

// GetContractKline kline /** Get K-line
func (cloudClient *CloudClient) GetContractKline(contractSymbol string, startTime, endTime, step int) (*CloudResponse, error) {
	params := NewParams()
	params["symbol"] = contractSymbol
	params["start_time"] = startTime
	params["end_time"] = endTime
	params["step"] = step
	return cloudClient.requestWithParams(GET, API_CONTRACT_KLINE_URL, params, NONE)
}

// GetContractMarkPriceKline mark kline /** Get MarkPrice K-line
func (cloudClient *CloudClient) GetContractMarkPriceKline(contractSymbol string, startTime, endTime, step int) (*CloudResponse, error) {
	params := NewParams()
	params["symbol"] = contractSymbol
	params["start_time"] = startTime
	params["end_time"] = endTime
	params["step"] = step
	return cloudClient.requestWithParams(GET, API_CONTRACT_MARK_PRICE_KLINE_URL, params, NONE)
}

// GetContractAssetsDetail assets-detail /** Get Contract Assets (KEYED)
func (cloudClient *CloudClient) GetContractAssetsDetail() (*CloudResponse, error) {
	return cloudClient.requestWithoutParams(GET, API_CONTRACT_ASSETS_DETAIL_URL, KEYED)
}

// GetContractTradeFeeRate order /** Get Trade Fee Rate (KEYED)
// Parameters:
// - symbol:  Symbol of the contract(like BTCUSDT)
func (cloudClient *CloudClient) GetContractTradeFeeRate(contractSymbol string) (*CloudResponse, error) {
	params := NewParams()
	params["symbol"] = contractSymbol
	return cloudClient.requestWithParams(GET, API_CONTRACT_TRADE_FEE_RATE_URL, params, KEYED)
}

// GetContractOrder order /** Get Order Detail (KEYED)
// Parameters:
// - symbol:  Symbol of the contract(like BTCUSDT)
// - orderId: Order ID
// - Options.account: Account type -copy_trading -futures
func (cloudClient *CloudClient) GetContractOrder(contractSymbol string, orderId string, options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	params["symbol"] = contractSymbol
	params["order_id"] = orderId
	return cloudClient.requestWithParams(GET, API_CONTRACT_ORDER_URL, params, KEYED)
}

// GetContractOrderHistory order-history /** Get Order History (KEYED)
// Parameters:
// - symbol:  Symbol of the contract(like BTCUSDT)
// - Options.start_time: Start time, default is the last 7 days
// - Options.end_time: End time, default is the last 7 days
// - Options.account: Account type -copy_trading -futures
// - Options.order_id: Order ID
// - Options.client_order_id: Client Order ID
func (cloudClient *CloudClient) GetContractOrderHistory(contractSymbol string, options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	params["symbol"] = contractSymbol
	return cloudClient.requestWithParams(GET, API_CONTRACT_ORDER_HISTORY_URL, params, KEYED)
}

// GetContractOpenOrders open orders /** Get All Open Orders (KEYED)
// Parameters:
// - Options.symbol: Symbol of the contract(like BTCUSDT)
// - Options.type: Order type -limit - market - trailing
// - Options.order_state: Order state -all(default) - partially_filled
// - Options.limit: The number of returned results, with a maximum of 100 and a default of 100
func (cloudClient *CloudClient) GetContractOpenOrders(options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	return cloudClient.requestWithParams(GET, API_CONTRACT_OPEN_ORDERS_URL, params, KEYED)
}

// GetContractCurrentPlanOrders  /** Get All Current Plan Orders (KEYED)
// Parameters:
// - Options.symbol: Symbol of the contract(like BTCUSDT)
// - Options.type: Order type -limit - market
// - Options.limit: The number of returned results, with a maximum of 100 and a default of 100
// - Options.plan_type: Plan order type -plan - profit_loss (default all)
func (cloudClient *CloudClient) GetContractCurrentPlanOrders(options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	return cloudClient.requestWithParams(GET, API_CONTRACT_CURRENT_PLAN_ORDER_URL, params, KEYED)
}

// GetContractPosition position /** Get Current Position (KEYED)
// Parameters:
// - Options.symbol: Symbol of the contract(like BTCUSDT)
// - Options.account: Account type -copy_trading -futures
func (cloudClient *CloudClient) GetContractPosition(options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	return cloudClient.requestWithParams(GET, API_CONTRACT_POSITION_URL, params, KEYED)
}

// GetContractPositionRisk /** Get Current Position Risk Details(KEYED)
// Parameters:
// - Options.symbol: Symbol of the contract(like BTCUSDT)
// - Options.account: Account type -copy_trading -futures
func (cloudClient *CloudClient) GetContractPositionRisk(options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	return cloudClient.requestWithParams(GET, API_CONTRACT_POSITION_RISK_URL, params, KEYED)
}

// GetContractTrades trades /** Get Order Trade (KEYED)
// Parameters:
// - Options.symbol: Symbol of the contract(like BTCUSDT) - optional
// - Options.start_time: Start time, default is the last 7 days
// - Options.end_time: End time, default is the last 7 days
// - Options.account: Account type -copy_trading -futures
// - Options.order_id: Order ID
// - Options.client_order_id: Client Order ID
func (cloudClient *CloudClient) GetContractTrades(options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	return cloudClient.requestWithParams(GET, API_CONTRACT_TRADES_URL, params, KEYED)
}

// GetContractTransactionHistory /** Get Transaction History (KEYED)
// Parameters:
// - Options.symbol: Symbol of the contract(like BTCUSDT)
// - Options.flow_type: Type
// - 0 = All (default)
// - 1 = Transfer
// - 2 = Realized PNL
// - 3 = Funding Fee
// - 4 = Commission Fee
// - 5 = Liquidation Clearance
// - Options.start_time: Start time, timestamp in ms
// - Options.end_time: End time, timestamp in ms
// - Options.page_size: Default 100; max 1000
// - Options.account: Account type -copy_trading -futures
func (cloudClient *CloudClient) GetContractTransactionHistory(options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	return cloudClient.requestWithParams(GET, API_CONTRACT_TRANSACTION_HISTORY_URL, params, KEYED)
}

// GetContractTransferList /** Get Transfer List (SIGNED)
// Parameters:
// - Options.currency: Currency (like USDT)
// - Options.time_start: Start time in milliseconds, (e.g. 1681701557927)
// - Options.time_end: End time in milliseconds, (e.g. 1681701557927)
// - Options.page: Number of pages, allowed range [1,1000]
// - Options.limit: Number of queries, allowed range [10,100]
// - Options.recvWindow: Trade time limit, allowed range (0,60000], default: 5000 milliseconds
func (cloudClient *CloudClient) GetContractTransferList(options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	return cloudClient.requestWithParams(POST, API_CONTRACT_TRANSFER_LIST_URL, params, SIGNED)
}

// ContractOrder submit_contract order params
type ContractOrder struct {
	Symbol                    string `json:"symbol,omitempty"`
	ClientOrderId             string `json:"client_order_id,omitempty"`
	Type                      string `json:"type,omitempty"`
	Side                      int    `json:"side,omitempty"`
	Leverage                  string `json:"leverage,omitempty"`
	OpenType                  string `json:"open_type,omitempty"`
	Mode                      int    `json:"mode,omitempty"`
	Price                     string `json:"price,omitempty"`
	Size                      int    `json:"size,omitempty"`
	StpMode                   int    `json:"stp_mode,omitempty"`
	PresetTakeProfitPriceType int    `json:"preset_take_profit_price_type,omitempty"`
	PresetStopLossPriceType   int    `json:"preset_stop_loss_price_type,omitempty"`
	PresetTakeProfitPrice     string `json:"preset_take_profit_price,omitempty"`
	PresetStopLossPrice       string `json:"preset_stop_loss_price,omitempty"`
}

// PostContractSubmitOrder submit-order /** Submit Order (SIGNED)
func (cloudClient *CloudClient) PostContractSubmitOrder(order ContractOrder) (*CloudResponse, error) {
	params := NewParams()
	AddToParams("symbol", order.Symbol, params)
	AddToParams("client_order_id", order.ClientOrderId, params)
	AddToParams("type", order.Type, params)
	AddToParams("side", order.Side, params)
	AddToParams("leverage", order.Leverage, params)
	AddToParams("open_type", order.OpenType, params)
	AddToParams("mode", order.Mode, params)
	AddToParams("price", order.Price, params)
	AddToParams("size", order.Size, params)
	AddToParams("stp_mode", order.StpMode, params)
	AddToParams("preset_take_profit_price_type", order.PresetTakeProfitPriceType, params)
	AddToParams("preset_stop_loss_price_type", order.PresetStopLossPriceType, params)
	AddToParams("preset_take_profit_price", order.PresetTakeProfitPrice, params)
	AddToParams("preset_stop_loss_price", order.PresetStopLossPrice, params)

	return cloudClient.requestWithParams(POST, API_CONTRACT_SUBMIT_ORDER_URL, params, SIGNED)
}

// PostContractCancelOrder cancel-order /** Cancel Order (SIGNED)
// Parameters:
// - symbol: Symbol of the contract(like BTCUSDT)
// - options.order_id: Order ID
// - options.client_order_id: Client-defined OrderId
func (cloudClient *CloudClient) PostContractCancelOrder(contractSymbol string, options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	params["symbol"] = contractSymbol
	return cloudClient.requestWithParams(POST, API_CONTRACT_CANCEL_ORDER_URL, params, SIGNED)
}

// PostContractCancelOrders cancel-orders /** Cancel All Orders (SIGNED)
// Parameters:
// - symbol: Symbol of the contract(like BTCUSDT)
func (cloudClient *CloudClient) PostContractCancelOrders(contractSymbol string) (*CloudResponse, error) {
	params := NewParams()
	params["symbol"] = contractSymbol
	return cloudClient.requestWithParams(POST, API_CONTRACT_CANCEL_ORDERS_URL, params, SIGNED)
}

type ContractPlanOrder struct {
	Symbol                    string `json:"symbol"`
	Type                      string `json:"type,omitempty"`
	Side                      int    `json:"side"`
	Leverage                  string `json:"leverage"`
	OpenType                  string `json:"open_type"`
	Mode                      int    `json:"mode,omitempty"`
	Size                      int    `json:"size"`
	TriggerPrice              string `json:"trigger_price"`
	ExecutivePrice            string `json:"executive_price"`
	PriceWay                  int    `json:"price_way"`
	PriceType                 int    `json:"price_type"`
	PlanCategory              int    `json:"plan_category"`
	PresetTakeProfitPriceType int    `json:"preset_take_profit_price_type"`
	PresetStopLossPriceType   int    `json:"preset_stop_loss_price_type"`
	PresetTakeProfitPrice     string `json:"preset_take_profit_price"`
	PresetStopLossPrice       string `json:"preset_stop_loss_price"`
}

// PostContractPlanOrder plan-order /** Submit Plan Order (SIGNED)
func (cloudClient *CloudClient) PostContractPlanOrder(planOrder ContractPlanOrder) (*CloudResponse, error) {
	params := NewParams()
	AddToParams("symbol", planOrder.Symbol, params)
	AddToParams("type", planOrder.Type, params)
	AddToParams("side", planOrder.Side, params)
	AddToParams("leverage", planOrder.Leverage, params)
	AddToParams("open_type", planOrder.OpenType, params)
	AddToParams("mode", planOrder.Mode, params)
	AddToParams("size", planOrder.Size, params)
	AddToParams("trigger_price", planOrder.TriggerPrice, params)
	AddToParams("executive_price", planOrder.ExecutivePrice, params)
	AddToParams("price_way", planOrder.PriceWay, params)
	AddToParams("price_type", planOrder.PriceType, params)
	AddToParams("plan_category", planOrder.PlanCategory, params)
	AddToParams("preset_take_profit_price_type", planOrder.PresetTakeProfitPriceType, params)
	AddToParams("preset_stop_loss_price_type", planOrder.PresetStopLossPriceType, params)
	AddToParams("preset_take_profit_price", planOrder.PresetTakeProfitPrice, params)
	AddToParams("preset_stop_loss_price", planOrder.PresetStopLossPrice, params)
	return cloudClient.requestWithParams(POST, API_CONTRACT_SUBMIT_PLAN_ORDER_URL, params, SIGNED)
}

// PostContractCancelPlanOrder cancel-plan-order /** Cancel Plan Order (SIGNED)
// Parameters:
// - symbol: Symbol of the contract(like BTCUSDT)
// - options.order_id: Order ID
// - options.client_order_id: Client Order ID
func (cloudClient *CloudClient) PostContractCancelPlanOrder(contractSymbol string, options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	params["symbol"] = contractSymbol
	return cloudClient.requestWithParams(POST, API_CONTRACT_CANCEL_PLAN_ORDER_URL, params, SIGNED)
}

// PostContractTransfer transfer /** Transfer (SIGNED)
// Parameters:
// - currency: Currency
// - amount: Transfer amount，allowed range[0.01,10000000000]
// - type: Transfer type  -spot_to_contract  -contract_to_spot
// - recvWindow: Trade time limit, allowed range (0,60000], default: 5000 milliseconds
func (cloudClient *CloudClient) PostContractTransfer(currency string, amount string, transferType string, recvWindow int) (*CloudResponse, error) {
	params := NewParams()
	params["currency"] = currency
	params["amount"] = amount
	params["type"] = transferType
	if recvWindow > 0 {
		params["recvWindow"] = recvWindow
	}
	return cloudClient.requestWithParams(POST, API_CONTRACT_TRANSFER_URL, params, SIGNED)
}

// PostContractSubmitLeverage submit-leverage /** Submit Leverage (SIGNED)
// Parameters:
// - symbol: Symbol of the contract(like BTCUSDT)
// - leverage: Order leverage
// - openType: Open type, required at close position  -cross  -isolated
func (cloudClient *CloudClient) PostContractSubmitLeverage(contractSymbol string, leverage string, openType string) (*CloudResponse, error) {
	params := NewParams()
	params["symbol"] = contractSymbol
	params["open_type"] = openType
	if leverage != "" {
		params["leverage"] = leverage
	}
	return cloudClient.requestWithParams(POST, API_CONTRACT_SUBMIT_LEVERAGE_URL, params, SIGNED)
}

// PostContractSubmitTpSlOrder /** Submit TP or SL Order (SIGNED)
// Parameters:
// - symbol: Symbol of the contract(like BTCUSDT)
// - orderType: Order type -take_profit -stop_loss
// - side: Order side -2=buy_close_short -3=sell_close_long
// - triggerPrice: Trigger price
// - executivePrice: Execution price
// - priceType: Trigger price type -1=last_price -2=fair_price
// - Options.size: Order size (Number of contracts) Default the size of position
// - Options.plan_category: TP/SL type -1=TP/SL(default) -2=Position TP/SL
// - Options.client_order_id: 	Client order ID
// - Options.category: 	Trigger order type, position TP/SL default market, -limit -market
func (cloudClient *CloudClient) PostContractSubmitTpSlOrder(contractSymbol string, orderType string, side int,
	triggerPrice string, executivePrice string, priceType int, options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	params["symbol"] = contractSymbol
	params["type"] = orderType
	params["side"] = side
	params["trigger_price"] = triggerPrice
	params["executive_price"] = executivePrice
	params["price_type"] = priceType
	return cloudClient.requestWithParams(POST, API_CONTRACT_SUBMIT_TP_SL_ORDER_URL, params, SIGNED)
}

// PostContractModifyPlanOrder /** Modify Plan Order (SIGNED)
// Parameters:
// - symbol: Symbol of the contract(like BTCUSDT)
// - orderType: Order type -limit -market
// - triggerPrice: Trigger price
// - priceType: Trigger price type -1=last_price -2=fair_price
// - Options.order_id: 	Order ID(order_id or client_order_id must give one)
// - Options.executive_price: Execution price for plan order, mandatory when type = limit
func (cloudClient *CloudClient) PostContractModifyPlanOrder(contractSymbol string, orderType string,
	triggerPrice string, priceType int, options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	params["symbol"] = contractSymbol
	params["type"] = orderType
	params["trigger_price"] = triggerPrice
	params["price_type"] = priceType
	return cloudClient.requestWithParams(POST, API_CONTRACT_MODIFY_PLAN_ORDER_URL, params, SIGNED)
}

// PostContractModifyPresetPlanOrder /** Modify Preset Plan Order (SIGNED)
// Parameters:
// - symbol: Symbol of the contract(like BTCUSDT)
// - orderId: Order ID
// - Options.preset_take_profit_price_type: Pre-set TP price type  -1=last_price(default)  -2=fair_price
// - Options.preset_stop_loss_price_type: Pre-set SL price type  -1=last_price(default) -2=fair_price
// - Options.preset_take_profit_price: Pre-set TP price
// - Options.preset_stop_loss_price: Pre-set SL price
func (cloudClient *CloudClient) PostContractModifyPresetPlanOrder(contractSymbol string, orderId string, options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	params["symbol"] = contractSymbol
	params["order_id"] = orderId
	return cloudClient.requestWithParams(POST, API_CONTRACT_MODIFY_PRESET_PLAN_ORDER_URL, params, SIGNED)
}

// PostContractModifyTpSlOrder /** Modify TP/SL Order (SIGNED)
// Parameters:
// - symbol: Symbol of the contract(like BTCUSDT)
// - triggerPrice: Trigger price
// - priceType: Trigger price type -1=last_price -2=fair_price
// - Options.order_id: Order ID(order_id or client_order_id must give one)
// - Options.client_order_id: Client order ID(order_id or client_order_id must give one)
// - Options.executive_price: Execution price for order, mandatory when plan_category =
// - Options.plan_category: TP/SL type -1=TP/SL -2=Position TP/SL
// - Options.category: Order type, Position TP/SL default market -limit -market
func (cloudClient *CloudClient) PostContractModifyTpSlOrder(contractSymbol string, triggerPrice string, priceType int, options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	params["symbol"] = contractSymbol
	params["trigger_price"] = triggerPrice
	params["price_type"] = priceType
	return cloudClient.requestWithParams(POST, API_CONTRACT_MODIFY_TP_SL_ORDER_URL, params, SIGNED)
}

type ContractTrailOrder struct {
	Symbol              string `json:"symbol"`
	Side                int    `json:"side"`
	Leverage            string `json:"leverage"`
	OpenType            string `json:"open_type"`
	Size                int    `json:"size"`
	ActivationPrice     string `json:"activation_price"`
	CallbackRate        string `json:"callback_rate"`
	ActivationPriceType int    `json:"activation_price_type"`
}

// PostContractTrailOrder plan-order /** Submit Trail Order (SIGNED)
func (cloudClient *CloudClient) PostContractTrailOrder(trailOrder ContractTrailOrder) (*CloudResponse, error) {
	params := NewParams()
	AddToParams("symbol", trailOrder.Symbol, params)
	AddToParams("side", trailOrder.Side, params)
	AddToParams("leverage", trailOrder.Leverage, params)
	AddToParams("open_type", trailOrder.OpenType, params)
	AddToParams("size", trailOrder.Size, params)
	AddToParams("activation_price", trailOrder.ActivationPrice, params)
	AddToParams("callback_rate", trailOrder.CallbackRate, params)
	AddToParams("activation_price_type", trailOrder.ActivationPriceType, params)
	return cloudClient.requestWithParams(POST, API_CONTRACT_SUBMIT_TRAIL_ORDER_URL, params, SIGNED)
}

// PostContractCancelTrailOrder cancel-trail-order /** Cancel Trail Order (SIGNED)
func (cloudClient *CloudClient) PostContractCancelTrailOrder(contractSymbol string, options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	params["symbol"] = contractSymbol
	return cloudClient.requestWithParams(POST, API_CONTRACT_CANCEL_TRAIL_ORDER_URL, params, SIGNED)
}

// v1.4.0 New APIs

// PostContractModifyLimitOrder modify-limit-order /** Modify Limit Orders (SIGNED)
// Parameters:
// - symbol: Symbol of the contract(like BTCUSDT)
// - Options.orderId: Order ID
// - Options.clientOrderId: Client Order ID
// - Options.price: New price
// - Options.size: New size
func (cloudClient *CloudClient) PostContractModifyLimitOrder(contractSymbol string, options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	params["symbol"] = contractSymbol
	return cloudClient.requestWithParams(POST, API_CONTRACT_MODIFY_LIMIT_ORDER_URL, params, SIGNED)
}

// PostContractCancelAllAfter cancel-all-after /** Timed Cancel All Orders (SIGNED)
// Parameters:
// - symbol: Symbol of the contract(like BTCUSDT)
// - timeout: Timeout in seconds
func (cloudClient *CloudClient) PostContractCancelAllAfter(contractSymbol string, timeout int) (*CloudResponse, error) {
	params := NewParams()
	params["symbol"] = contractSymbol
	params["timeout"] = timeout
	return cloudClient.requestWithParams(POST, API_CONTRACT_CANCEL_ALL_AFTER_URL, params, SIGNED)
}

// PostContractSetPositionMode set-position-mode /** Set Position Mode (SIGNED)
// Parameters:
// - positionMode: Position mode -hedge_mode -one_way_mode
func (cloudClient *CloudClient) PostContractSetPositionMode(positionMode string) (*CloudResponse, error) {
	params := NewParams()
	params["position_mode"] = positionMode
	return cloudClient.requestWithParams(POST, API_CONTRACT_SET_POSITION_MODE_URL, params, SIGNED)
}

// GetContractPositionMode get-position-mode /** Get Position Mode (KEYED)
func (cloudClient *CloudClient) GetContractPositionMode() (*CloudResponse, error) {
	return cloudClient.requestWithoutParams(GET, API_CONTRACT_GET_POSITION_MODE_URL, KEYED)
}

// GetContractPositionV2 position-v2 /** Get Current Position V2 (KEYED)
// Parameters:
// - Options.symbol: Symbol of the contract(like BTCUSDT)
// - Options.account: Account type -copy_trading -contract
func (cloudClient *CloudClient) GetContractPositionV2(options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	return cloudClient.requestWithParams(GET, API_CONTRACT_POSITION_V2_URL, params, KEYED)
}

// GetContractLeverageBracket leverage-bracket /** Get Current Leverage Risk Limit
// Parameters:
// - Options.symbol: Symbol of the contract(like BTCUSDT)
func (cloudClient *CloudClient) GetContractLeverageBracket(options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	return cloudClient.requestWithParams(GET, API_CONTRACT_LEVERAGE_BRACKET_URL, params, NONE)
}

// GetContractMarketTrade market-trade /** Query the latest trade data
// Parameters:
// - symbol: Symbol of the contract(like BTCUSDT)
// - limit: Number of trades to return, default 50, max 1000
func (cloudClient *CloudClient) GetContractMarketTrade(contractSymbol string, limit int) (*CloudResponse, error) {
	params := NewParams()
	params["symbol"] = contractSymbol
	params["limit"] = limit
	return cloudClient.requestWithParams(GET, API_CONTRACT_MARKET_TRADE_URL, params, NONE)
}

// GetContractFundingRateV2 funding-rate-v2 /** Get Current Funding Rate V2
// Parameters:
// - Options.symbol: Symbol of the contract(like BTCUSDT) - optional, all pairs by default
func (cloudClient *CloudClient) GetContractFundingRateV2(options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	return cloudClient.requestWithParams(GET, API_CONTRACT_FUNDING_RATE_V2_URL, params, NONE)
}

// GetContractAutoRepayment auto_repayment /** Get Auto Repayment Records (KEYED)
// Parameters:
// - Options.start_time: Start time, timestamp in seconds
// - Options.end_time: End time, timestamp in seconds
// - Options.page: Current page
// - Options.size: Query size
// - Options.from_coin_code: Repayment currency
// - Options.type: Repayment type (e.g. AUTO_REPAY)
func (cloudClient *CloudClient) GetContractAutoRepayment(options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	return cloudClient.requestWithParams(GET, API_CONTRACT_AUTO_REPAYMENT_URL, params, KEYED)
}

// GetContractCrossCollateralInterestLog interest_log /** Get Cross Collateral Interest Log (KEYED)
// Parameters:
// - Options.start_time: Start time, timestamp in seconds (default last 7 days)
// - Options.end_time: End time, timestamp in seconds (max interval 90 days)
// - Options.page: Current page
// - Options.size: Query size
// - Options.coin_code: Currency
func (cloudClient *CloudClient) GetContractCrossCollateralInterestLog(options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	return cloudClient.requestWithParams(GET, API_CONTRACT_CROSS_COLLATERAL_INTEREST_LOG_URL, params, KEYED)
}

// GetContractAffiliateRebateUser /** Get Affiliate Rebate of a Single User (KEYED)
// Parameters:
// - cid: User CID
// - startTime: Start time, timestamp in seconds
// - endTime: End time, timestamp in seconds (max interval 60 days)
func (cloudClient *CloudClient) GetContractAffiliateRebateUser(cid int64, startTime int64, endTime int64) (*CloudResponse, error) {
	params := NewParams()
	params["cid"] = cid
	params["start_time"] = startTime
	params["end_time"] = endTime
	return cloudClient.requestWithParams(GET, API_CONTRACT_AFFILIATE_REBATE_USER_URL, params, KEYED)
}

// GetContractAffiliateRebateApi /** Get Affiliate API Rebate of a Single User (KEYED)
// Parameters:
// - cid: User CID
// - startTime: Start time, timestamp in seconds
// - endTime: End time, timestamp in seconds (max interval 60 days)
func (cloudClient *CloudClient) GetContractAffiliateRebateApi(cid int64, startTime int64, endTime int64) (*CloudResponse, error) {
	params := NewParams()
	params["cid"] = cid
	params["start_time"] = startTime
	params["end_time"] = endTime
	return cloudClient.requestWithParams(GET, API_CONTRACT_AFFILIATE_REBATE_API_URL, params, KEYED)
}

// GetContractAffiliateInviteCheck /** Check Whether a User Is Invited (KEYED)
// Parameters:
// - cid: User CID
func (cloudClient *CloudClient) GetContractAffiliateInviteCheck(cid int64) (*CloudResponse, error) {
	params := NewParams()
	params["cid"] = cid
	return cloudClient.requestWithParams(GET, API_CONTRACT_AFFILIATE_INVITE_CHECK_URL, params, KEYED)
}

// GetContractAffiliateRebateInviteUser rebate-inviteUser /** Get Invited Customer Rebate List (KEYED)
// Parameters:
// - startTime: Start time, timestamp in seconds
// - endTime: End time, timestamp in seconds (max interval 60 days)
// - page: Current page
// - size: Page size (max 50 records returned)
// - Options.cid: User CID - optional
func (cloudClient *CloudClient) GetContractAffiliateRebateInviteUser(startTime int64, endTime int64, page int, size int, options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	params["start_time"] = startTime
	params["end_time"] = endTime
	params["page"] = page
	params["size"] = size
	return cloudClient.requestWithParams(GET, API_CONTRACT_AFFILIATE_REBATE_INVITE_USER_URL, params, KEYED)
}

// GetContractAffiliateDepositWithdrawalList deposit-withdrawal-list /** Get Invited Users Deposit/Withdraw List (KEYED)
// Parameters:
// - cid: User CID
// - startTime: Start time, timestamp in seconds
// - endTime: End time, timestamp in seconds (max interval 60 days)
// - page: Current page
// - size: Page size (max 50 records returned)
// - Options.type: 1 deposit, 2 withdraw - optional
func (cloudClient *CloudClient) GetContractAffiliateDepositWithdrawalList(cid int64, startTime int64, endTime int64, page int, size int, options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	params["cid"] = cid
	params["start_time"] = startTime
	params["end_time"] = endTime
	params["page"] = page
	params["size"] = size
	return cloudClient.requestWithParams(GET, API_CONTRACT_AFFILIATE_DEPOSIT_WITHDRAWAL_LIST_URL, params, KEYED)
}

// GetContractAffiliateCustomerInfo aff-customer-info /** Get Invited User Futures Account Info (KEYED)
// Parameters:
// - userId: Invited user ID
func (cloudClient *CloudClient) GetContractAffiliateCustomerInfo(userId int64) (*CloudResponse, error) {
	params := NewParams()
	params["userId"] = userId
	return cloudClient.requestWithParams(GET, API_CONTRACT_AFFILIATE_CUSTOMER_INFO_URL, params, KEYED)
}

// PostContractClaimDemoAssets claim /** Claim Demo Trading Assets (SIGNED)
// No request parameters; claims demo trading assets for the demo account.
func (cloudClient *CloudClient) PostContractClaimDemoAssets() (*CloudResponse, error) {
	return cloudClient.requestWithParams(POST, API_CONTRACT_CLAIM_URL, NewParams(), SIGNED)
}

// GetContractAffiliateRebateList rebate-list /** Get Affiliate Rebate List (KEYED)
// Parameters:
// - currency: Query currency
// - page: Current page
// - size: Page size
// - Options.user_id: Query user ID - optional
// - Options.rebate_start_time: Rebate start time, timestamp in seconds
// - Options.rebate_end_time: Rebate end time, timestamp in seconds
// - Options.register_start_time: Register start time, timestamp in seconds
// - Options.register_end_time: Register end time, timestamp in seconds
func (cloudClient *CloudClient) GetContractAffiliateRebateList(currency string, page int, size int, options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	params["currency"] = currency
	params["page"] = page
	params["size"] = size
	return cloudClient.requestWithParams(GET, API_CONTRACT_AFFILIATE_REBATE_LIST_URL, params, KEYED)
}

// PostContractCloseAllPosition close-all-position /** Close All Positions (SIGNED)
// Parameters:
// - contractType: Contract type -1(USDT-FUTURES) -2(COIN-FUTURES)
// - Options.symbol: Symbol of the contract(like BTCUSDT); close all positions of all symbols if omitted
// - Options.position_side: Position side -long -short; close all sides if omitted
func (cloudClient *CloudClient) PostContractCloseAllPosition(contractType int, options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	params["contractType"] = contractType
	return cloudClient.requestWithParams(POST, API_CONTRACT_CLOSE_ALL_POSITION_URL, params, SIGNED)
}

// PostContractAccountTransfer account/v1/transfer /** Funding Account Transfer (SIGNED)
// Parameters:
// - currency: Currency (e.g. USDT)
// - amount: Transfer amount
// - transferType: Transfer direction -fund_to_contract -contract_to_fund
func (cloudClient *CloudClient) PostContractAccountTransfer(currency string, amount string, transferType string) (*CloudResponse, error) {
	params := NewParams()
	params["currency"] = currency
	params["amount"] = amount
	params["type"] = transferType
	return cloudClient.requestWithParams(POST, API_CONTRACT_ACCOUNT_TRANSFER_URL, params, SIGNED)
}

// GetContractAffiliateTradeList trade-list /** Get Affiliate Trade List (KEYED)
// Parameters:
// - userId: Query user ID
// - queryType: Query type -1(USDT-M) -2(Coin-M)
// - page: Current page
// - size: Page size
// - Options.start_time: Start time, timestamp in seconds
// - Options.end_time: End time, timestamp in seconds
func (cloudClient *CloudClient) GetContractAffiliateTradeList(userId int64, queryType int, page int, size int, options ...map[string]interface{}) (*CloudResponse, error) {
	params := CreateParams(options...)
	params["user_id"] = userId
	params["type"] = queryType
	params["page"] = page
	params["size"] = size
	return cloudClient.requestWithParams(GET, API_CONTRACT_AFFILIATE_TRADE_LIST_URL, params, KEYED)
}
