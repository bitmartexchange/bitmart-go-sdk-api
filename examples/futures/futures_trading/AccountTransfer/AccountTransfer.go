package main

import (
	"github.com/bitmartexchange/bitmart-go-sdk-api"
	"log"
)

/*
POST /contract/private/account/v1/transfer
Doc: https://developer.bitmart.com/futures/futures-trading/account-transfer
*/
func main() {
	client := bitmart.NewClient(bitmart.Config{
		Url:           bitmart.API_URL_V2_PRO,
		ApiKey:        "Your API KEY",
		SecretKey:     "Your Secret KEY",
		Memo:          "Your Memo",
		TimeoutSecond: 5,
	})

	// Funding Account Transfer (SIGNED)
	var ac, err = client.PostContractAccountTransfer("USDT", "10", "fund_to_contract")
	if err != nil {
		log.Panic(err)
	} else {
		log.Println(ac.Response)
	}
}
