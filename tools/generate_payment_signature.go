package main

import (
	"fmt"
	"manjo-payment/utils"
	"strconv"
)

func main() {
	referenceNo := "A0000000172"
	partnerReferenceNo := "DIRECT-API-NMS-99999"
	status := "SUCCESS"
	amount := 10000.00

	message := referenceNo + partnerReferenceNo + status + strconv.FormatFloat(amount, 'f', 2, 64)
	signature := utils.GenerateSignature(message)

	fmt.Println("✅ Payment Signature:", signature)

	fmt.Printf(`{
  "originalReferenceNo": "%s",
  "originalPartnerReferenceNo": "%s",
  "transactionStatusDesc": "%s",
  "paidTime": "2025-10-03T10:00:00+07:00",
  "amount": %.2f,
  "signature": "%s"
}`, referenceNo, partnerReferenceNo, status, amount, signature)
}
