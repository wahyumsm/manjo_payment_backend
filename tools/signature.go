package main

import (
	"fmt"
	"manjo-payment/utils"
	"strconv"
)

func main() {
	merchantID := "EP27842182"
	amountTrxID := "TRX12345"
	referenceNumber := "REF12345"
	amount := 10000.00

	message := merchantID + amountTrxID + referenceNumber + strconv.FormatFloat(amount, 'f', 2, 64)
	signature := utils.GenerateSignature(message)

	fmt.Println("Signature:", signature)
}
