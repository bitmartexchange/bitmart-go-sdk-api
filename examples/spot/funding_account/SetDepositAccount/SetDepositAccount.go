package main

import (
	"github.com/bitmartexchange/bitmart-go-sdk-api"
	"log"
)

/*
POST /account/v1/set-deposit-account
Doc: https://developer.bitmart.com/spot/spot-funding/account-set-deposit
*/
func main() {
	client := bitmart.NewClient(bitmart.Config{
		ApiKey:        "Your API KEY",
		SecretKey:     "Your Secret KEY",
		Memo:          "Your Memo",
		TimeoutSecond: 5,
	})

	// Set Deposit Account (SIGNED)
	var ac, err = client.PostAccountSetDepositAccount("SPOT")
	if err != nil {
		log.Panic(err)
	} else {
		log.Println(ac.Response)
	}
}
