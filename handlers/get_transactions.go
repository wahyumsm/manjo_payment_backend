package handlers

import (
	"encoding/json"
	"manjo-payment/config"
	"net/http"
	"time"
)

type Transaction struct {
	ID                     int        `json:"id"`
	MerchantID             string     `json:"merchant_id"`
	AmountTrxID            string     `json:"amount_trx_id"`
	PartnerReferenceNumber string     `json:"partner_reference_number"`
	ReferenceNumber        string     `json:"reference_number"`
	Amount                 float64    `json:"amount"`
	Status                 string     `json:"status"`
	TransactionDate        time.Time  `json:"transaction_date"`
	PaidDate               *time.Time `json:"paid_date,omitempty"`
}

func GetAllTransactionsHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := config.DB.Query(`
		SELECT id, merchant_id, amount_trx_id, partner_reference_number, reference_number, amount, status, transaction_date, paid_date 
		FROM transactions 
		ORDER BY id DESC
	`)
	if err != nil {
		http.Error(w, "DB Error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var transactions []Transaction

	for rows.Next() {
		var t Transaction
		if err := rows.Scan(
			&t.ID,
			&t.MerchantID,
			&t.AmountTrxID,
			&t.PartnerReferenceNumber,
			&t.ReferenceNumber,
			&t.Amount,
			&t.Status,
			&t.TransactionDate,
			&t.PaidDate,
		); err != nil {
			http.Error(w, "DB Scan Error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		transactions = append(transactions, t)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactions)
}
