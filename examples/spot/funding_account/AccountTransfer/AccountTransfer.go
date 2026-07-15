package main

import (
	"github.com/bitmartexchange/bitmart-go-sdk-api"
	"log"
)

/*
POST /account/v1/transfer
Doc: https://developer.bitmart.com/spot/spot-funding/account-transfer
*/
func main() {
	client := bitmart.NewClient(bitmart.Config{
		ApiKey:        "Your API KEY",
		SecretKey:     "Your Secret KEY",
		Memo:          "Your Memo",
		TimeoutSecond: 5,
	})

	// Funding Account Transfer (SIGNED)
	var ac, err = client.PostAccountTransfer("USDT", "10", "spot_to_fund")
	if err != nil {
		log.Panic(err)
	} else {
		log.Println(ac.Response)
	}
}
