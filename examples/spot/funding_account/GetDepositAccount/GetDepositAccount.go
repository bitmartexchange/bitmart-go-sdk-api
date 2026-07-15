package main

import (
	"github.com/bitmartexchange/bitmart-go-sdk-api"
	"log"
)

/*
GET /account/v1/get-deposit-account
Doc: https://developer.bitmart.com/spot/spot-funding/get-deposit-account
*/
func main() {
	client := bitmart.NewClient(bitmart.Config{
		ApiKey:        "Your API KEY",
		SecretKey:     "Your Secret KEY",
		Memo:          "Your Memo",
		TimeoutSecond: 5,
	})

	// Get Default Deposit Account (KEYED)
	var ac, err = client.GetAccountDepositAccount()
	if err != nil {
		log.Panic(err)
	} else {
		log.Println(ac.Response)
	}
}
