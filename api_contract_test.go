package bitmart

import (
	"log"
	"testing"
	"time"
)

// GET https://api-cloud-v2.bitmart.com/contract/public/details
func TestGetContractDetails(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractDetails("BTCUSDT")
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/public/depth
func TestGetContractDepth(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractDepth("BTCUSDT")
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/public/open-interest
func TestGetContractOpenInterest(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractOpenInterest("BTCUSDT")
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/public/funding-rate
func TestGetContractFundingRate(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractFundingRate("BTCUSDT")
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/public/funding-rate-history
func TestGetContractFundingRateHistory(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractFundingRateHistory("BTCUSDT", 10)
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/public/kline
func TestGetContractKline(t *testing.T) {
	c := NewTestFuturesClient()
	now := time.Now().Unix()
	ac, err := c.GetContractKline("BTCUSDT", int(now-3600*24), int(now), 5)
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/public/markprice-kline
func TestGetContractMarkPriceKline(t *testing.T) {
	c := NewTestFuturesClient()
	now := time.Now().Unix()
	ac, err := c.GetContractMarkPriceKline("BTCUSDT", int(now-3600*24), int(now), 5)
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/assets-detail
func TestGetContractAssetsDetail(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractAssetsDetail()
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/trade-fee-rate
func TestGetContractTradeFeeRate(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractTradeFeeRate("BTCUSDT")
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/order
func TestGetContractOrder(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractOrder("BTCUSDT", "220609666322019")
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}

	// Test with account parameter
	ac2, err2 := c.GetContractOrder("BTCUSDT", "220609666322019", map[string]interface{}{
		"account": "futures",
	})
	if err2 != nil {
		log.Panic(err2)
	} else {
		PrintResponse(ac2)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/order-history
func TestGetContractOrderHistory(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractOrderHistory("BTCUSDT")
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}

	now := time.Now().Unix()
	ac2, err2 := c.GetContractOrderHistory("BTCUSDT", map[string]interface{}{
		"start_time": int(now - 3600),
		"end_time":   int(now),
		"account":    "futures",
	})
	if err2 != nil {
		log.Panic(err2)
	} else {
		PrintResponse(ac2)
	}

	// Test with order_id and client_order_id
	ac3, err3 := c.GetContractOrderHistory("BTCUSDT", map[string]interface{}{
		"order_id":        "123456789",
		"client_order_id": "client_order_123",
		"account":         "futures",
	})
	if err3 != nil {
		log.Panic(err3)
	} else {
		PrintResponse(ac3)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/get-open-orders
func TestGetContractOpenOrders(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractOpenOrders()
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}

	ac2, err2 := c.GetContractOpenOrders(map[string]interface{}{
		"symbol":      "BTCUSDT",
		"type":        "limit",
		"order_state": "all",
		"limit":       10,
	})
	if err2 != nil {
		log.Panic(err2)
	} else {
		PrintResponse(ac2)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/current-plan-order
func TestGetContractCurrentPlanOrder(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractCurrentPlanOrders(map[string]interface{}{
		"symbol":    "BTCUSDT",
		"type":      "limit",
		"limit":     10,
		"plan_type": "plan",
	})
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/position
func TestGetContractPosition(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractPosition()
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}

	ac2, err2 := c.GetContractPosition(map[string]interface{}{
		"symbol": "BTCUSDT",
	})
	if err2 != nil {
		log.Panic(err2)
	} else {
		PrintResponse(ac2)
	}

	// Test with account parameter
	ac3, err3 := c.GetContractPosition(map[string]interface{}{
		"symbol":  "BTCUSDT",
		"account": "futures",
	})
	if err3 != nil {
		log.Panic(err3)
	} else {
		PrintResponse(ac3)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/position-risk
func TestGetContractPositionRisk(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractPositionRisk()
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}

	ac2, err2 := c.GetContractPositionRisk(map[string]interface{}{
		"symbol": "BTCUSDT",
	})
	if err2 != nil {
		log.Panic(err2)
	} else {
		PrintResponse(ac2)
	}

	// Test with account parameter
	ac3, err3 := c.GetContractPositionRisk(map[string]interface{}{
		"symbol":  "BTCUSDT",
		"account": "futures",
	})
	if err3 != nil {
		log.Panic(err3)
	} else {
		PrintResponse(ac3)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/trades
func TestGetContractTrades(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractTrades()
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}

	// Test with symbol parameter
	ac2, err2 := c.GetContractTrades(map[string]interface{}{
		"symbol": "BTCUSDT",
	})
	if err2 != nil {
		log.Panic(err2)
	} else {
		PrintResponse(ac2)
	}

	now := time.Now().Unix()
	ac3, err3 := c.GetContractTrades(map[string]interface{}{
		"symbol":     "BTCUSDT",
		"start_time": int(now - 3600),
		"end_time":   int(now),
		"account":    "futures",
	})
	if err3 != nil {
		log.Panic(err3)
	} else {
		PrintResponse(ac3)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/transaction-history
func TestGetContractTransactionHistory(t *testing.T) {
	c := NewTestFuturesClient()
	now := time.Now().Unix()
	ac, err := c.GetContractTransactionHistory(map[string]interface{}{
		"symbol":     "BTCUSDT",
		"flow_type":  0,
		"page_size":  12,
		"start_time": int(now-3600) * 1000,
		"end_time":   int(now) * 1000,
		"account":    "futures",
	})
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// POST https://api-cloud-v2.bitmart.com/account/v1/transfer-contract-list
func TestGetContractTransferList(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractTransferList(map[string]interface{}{
		"page":     1,
		"limit":    10,
		"currency": "USDT",
	})
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/submit-order
func TestPostContractSubmitOrder(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractSubmitOrder(ContractOrder{
		Symbol:   "ETHUSDT",
		Side:     4,
		Type:     "limit",
		Leverage: "1",
		OpenType: "isolated",
		Size:     10,
		Price:    "2000",
		StpMode:  1,
	})
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/cancel-order
func TestPostContractCancelOrder(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractCancelOrder("ETHUSDT")
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}

	ac2, err2 := c.PostContractCancelOrder("ETHUSDT", map[string]interface{}{
		"order_id": "12321313",
	})
	if err2 != nil {
		log.Panic(err2)
	} else {
		PrintResponse(ac2)
	}

	ac3, err3 := c.PostContractCancelOrder("ETHUSDT", map[string]interface{}{
		"client_order_id": "12321313",
	})
	if err3 != nil {
		log.Panic(err3)
	} else {
		PrintResponse(ac3)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/cancel-orders
func TestPostContractCancelOrders(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractCancelOrders("ETHUSDT")
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/submit-plan-order
func TestPostContractPlanOrder(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractPlanOrder(ContractPlanOrder{
		Symbol:         "ETHUSDT",
		Side:           4,
		Type:           "limit",
		Leverage:       "1",
		OpenType:       "isolated",
		Size:           10,
		Mode:           1,
		TriggerPrice:   "2000",
		ExecutivePrice: "1800",
		PriceWay:       1,
		PriceType:      1,
	})
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/cancel-plan-order
func TestPostContractCancelPlanOrder(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractCancelPlanOrder("ETHUSDT")
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}

	ac2, err2 := c.PostContractCancelPlanOrder("ETHUSDT", map[string]interface{}{
		"order_id": "220906179559421",
	})
	if err2 != nil {
		log.Panic(err2)
	} else {
		PrintResponse(ac2)
	}

}

// POST https://api-cloud-v2.bitmart.com/account/v1/transfer-contract
func TestPostContractTransfer(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractTransfer("USDT", "100", "spot_to_contract", 5000)
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/submit-leverage
func TestPostContractSubmitLeverage(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractSubmitLeverage("ETHUSDT", "10", "cross")
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/submit-tp-sl-order
func TestPostContractSubmitTpSlOrder(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractSubmitTpSlOrder(
		"ETHUSDT",
		"take_profit",
		2,
		"2000",
		"1450",
		1,
		map[string]interface{}{
			"plan_category":   1,
			"client_order_id": "123123123123",
			"category":        "limit",
		},
	)
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/modify-plan-order
func TestPostContractModifyPlanOrder(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractModifyPlanOrder(
		"ETHUSDT",
		"limit",
		"2000",
		1,
		map[string]interface{}{
			"client_order_id": "123123123123",
			"executive_price": "1450",
		},
	)
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/modify-preset-plan-order
func TestPostContractModifyPresetPlanOrder(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractModifyPresetPlanOrder(
		"ETHUSDT",
		"220609666322019",
		map[string]interface{}{
			"preset_take_profit_price":      "2000",
			"preset_stop_loss_price":        "1900",
			"preset_take_profit_price_type": 1,
			"preset_stop_loss_price_type":   1,
		},
	)
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/modify-tp-sl-order
func TestPostContractModifyTpSlOrder(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractModifyTpSlOrder(
		"ETHUSDT",
		"2100",
		2,
		map[string]interface{}{
			"executive_price": "2100",
			"order_id":        "q232434234234",
			"plan_category":   2,
			"category":        "limit",
		},
	)
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/submit-trail-order
func TestPostContractTrailOrder(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractTrailOrder(ContractTrailOrder{
		Symbol:              "BTCUSDT",
		Side:                1,
		Leverage:            "5",
		OpenType:            "isolated",
		Size:                1,
		ActivationPrice:     "81000",
		CallbackRate:        "2",
		ActivationPriceType: 1,
	})
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/cancel-trail-order
func TestPostContractCancelTrailOrder(t *testing.T) {
	c := NewTestFuturesClient()
	//ac, err := c.PostContractCancelTrailOrder("BTCUSDT", map[string]interface{}{
	//	"order_id": "60604000002",
	//})
	ac, err := c.PostContractCancelTrailOrder("BTCUSDT")
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// v1.4.0 New API Tests

// POST https://api-cloud-v2.bitmart.com/contract/private/modify-limit-order
func TestPostContractModifyLimitOrder(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractModifyLimitOrder("BTCUSDT", map[string]interface{}{
		"client_order_id": "123123123123",
		"price":           "100",
	})
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}

	// Test with client_order_id
	ac2, err2 := c.PostContractModifyLimitOrder("BTCUSDT", map[string]interface{}{
		"order_id": 1231231231312312,
		"size":     100,
	})

	if err2 != nil {
		log.Panic(err2)
	} else {
		PrintResponse(ac2)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/cancel-all-after
func TestPostContractCancelAllAfter(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractCancelAllAfter("BTCUSDT", 60)
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/set-position-mode
func TestPostContractSetPositionMode(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractSetPositionMode("hedge_mode") // hedge_mode,one_way_mode
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/get-position-mode
func TestGetContractPositionMode(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractPositionMode()
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/position-v2
func TestGetContractPositionV2(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractPositionV2()
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}

	// Test with symbol parameter
	ac2, err2 := c.GetContractPositionV2(map[string]interface{}{
		"symbol": "BTCUSDT",
	})
	if err2 != nil {
		log.Panic(err2)
	} else {
		PrintResponse(ac2)
	}

	// Test with account parameter
	ac3, err3 := c.GetContractPositionV2(map[string]interface{}{
		"account": "futures",
	})
	if err3 != nil {
		log.Panic(err3)
	} else {
		PrintResponse(ac3)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/public/leverage-bracket
func TestGetContractLeverageBracket(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractLeverageBracket()
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}

	ac2, err2 := c.GetContractLeverageBracket(map[string]interface{}{
		"symbol": "BTCUSDT",
	})
	if err2 != nil {
		log.Panic(err2)
	} else {
		PrintResponse(ac2)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/public/market-trade
func TestGetContractMarketTrade(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractMarketTrade("BTCUSDT", 50)
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/public/funding-rate-v2
func TestGetContractFundingRateV2(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractFundingRateV2(map[string]interface{}{
		"symbol": "BTCUSDT",
	})
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/auto_repayment
func TestGetContractAutoRepayment(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractAutoRepayment(map[string]interface{}{
		"from_coin_code": "USDT",
		"size":           1000,
	})
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/cross_collateral/interest_log
func TestGetContractCrossCollateralInterestLog(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractCrossCollateralInterestLog(map[string]interface{}{
		"coin_code": "USDT",
		"size":      1,
	})
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/affiliate/rebate-user
func TestGetContractAffiliateRebateUser(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractAffiliateRebateUser(123456789, 1735660800, 1740844800)
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/affiliate/rebate-api
func TestGetContractAffiliateRebateApi(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractAffiliateRebateApi(123456789, 1735660800, 1740844800)
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/affiliate/invite-check
func TestGetContractAffiliateInviteCheck(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractAffiliateInviteCheck(123456789)
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/affiliate/rebate-inviteUser
func TestGetContractAffiliateRebateInviteUser(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractAffiliateRebateInviteUser(1735660800, 1740844800, 1, 50, map[string]interface{}{
		"cid": 123456789,
	})
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/affiliate/deposit-withdrawal-list
func TestGetContractAffiliateDepositWithdrawalList(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractAffiliateDepositWithdrawalList(123456789, 1735660800, 1740844800, 1, 50, map[string]interface{}{
		"type": 1,
	})
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/affiliate/aff-customer-info
func TestGetContractAffiliateCustomerInfo(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractAffiliateCustomerInfo(123456789)
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/claim
func TestPostContractClaimDemoAssets(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractClaimDemoAssets()
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/affiliate/rebate-list
func TestGetContractAffiliateRebateList(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractAffiliateRebateList("USDT", 1, 50, map[string]interface{}{
		"user_id": 123456789,
	})
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// GET https://api-cloud-v2.bitmart.com/contract/private/affiliate/trade-list
func TestGetContractAffiliateTradeList(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.GetContractAffiliateTradeList(123456789, 1, 1, 50)
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/close-all-position
func TestPostContractCloseAllPosition(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractCloseAllPosition(1, map[string]interface{}{
		"symbol":        "BTCUSDT",
		"position_side": "long",
	})
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}

// POST https://api-cloud-v2.bitmart.com/contract/private/account/v1/transfer
func TestPostContractAccountTransfer(t *testing.T) {
	c := NewTestFuturesClient()
	ac, err := c.PostContractAccountTransfer("USDT", "10", "fund_to_contract")
	if err != nil {
		log.Panic(err)
	} else {
		PrintResponse(ac)
	}
}
