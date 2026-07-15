package main

import (
	"github.com/bitmartexchange/bitmart-go-sdk-api"
	"log"
)

/*
POST /contract/private/close-all-position
Doc: https://developer.bitmart.com/futures/futures-trading/close-all-position
*/
func main() {
	client := bitmart.NewClient(bitmart.Config{
		Url:           bitmart.API_URL_V2_PRO,
		ApiKey:        "Your API KEY",
		SecretKey:     "Your Secret KEY",
		Memo:          "Your Memo",
		TimeoutSecond: 5,
	})

	// Close All Positions (SIGNED)
	var ac, err = client.PostContractCloseAllPosition(1, map[string]interface{}{"symbol": "BTCUSDT", "position_side": "long"})
	if err != nil {
		log.Panic(err)
	} else {
		log.Println(ac.Response)
	}
}
