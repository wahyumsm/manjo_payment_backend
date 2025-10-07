package models

import "time"

type Transaction struct {
	ID                 int        `json:"id"`
	MerchantID         string     `json:"merchant_id"`
	TrxID              string     `json:"trx_id"`
	PartnerReferenceNo string     `json:"partner_reference_no"`
	ReferenceNo        string     `json:"reference_no"`
	Amount             float64    `json:"amount"`
	Status             string     `json:"status"`
	TransactionDate    time.Time  `json:"transaction_date"`
	PaidDate           *time.Time `json:"paid_date,omitempty"`
}
