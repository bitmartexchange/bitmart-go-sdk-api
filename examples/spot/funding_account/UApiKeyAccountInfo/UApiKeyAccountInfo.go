package main

import (
	"github.com/bitmartexchange/bitmart-go-sdk-api"
	"log"
)

/*
GET /uapi-key/v1/account/info
Doc: https://developer.bitmart.com/spot/uapi-key/account-info
*/
func main() {
	client := bitmart.NewClient(bitmart.Config{
		ApiKey:        "Your API KEY",
		SecretKey:     "Your Secret KEY",
		Memo:          "Your Memo",
		TimeoutSecond: 5,
	})

	// Get Account Info (KEYED)
	var ac, err = client.GetUApiKeyAccountInfo()
	if err != nil {
		log.Panic(err)
	} else {
		log.Println(ac.Response)
	}
}
