package handlers

import (
	"encoding/json"
	"manjo-payment/config"
	"manjo-payment/utils"
	"net/http"
	"strconv"
	"time"
)

type QRPaymentRequest struct {
	OriginalReferenceNo        string  `json:"originalReferenceNo"`
	OriginalPartnerReferenceNo string  `json:"originalPartnerReferenceNo"`
	TransactionStatusDesc      string  `json:"transactionStatusDesc"`
	PaidTime                   string  `json:"paidTime"`
	Amount                     float64 `json:"amount"`
	Signature                  string  `json:"signature"`
}

func QRPaymentHandler(w http.ResponseWriter, r *http.Request) {
	var req QRPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	message := req.OriginalReferenceNo + req.OriginalPartnerReferenceNo + req.TransactionStatusDesc + strconv.FormatFloat(req.Amount, 'f', 2, 64)
	if !utils.ValidateSignature(utils.SecretKey, message, req.Signature) {
		http.Error(w, "Unauthorized - Invalid Signature", http.StatusUnauthorized)
		return
	}

	paidTime, err := time.Parse(time.RFC3339, req.PaidTime)
	if err != nil {
		http.Error(w, "Invalid paidTime format", http.StatusBadRequest)
		return
	}

	result, err := config.DB.Exec(`
		UPDATE transactions
		SET status=$1, paid_date=$2
		WHERE reference_no=$3
	`, req.TransactionStatusDesc, paidTime, req.OriginalReferenceNo)
	if err != nil {
		http.Error(w, "DB Error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Transaction not found", http.StatusNotFound)
		return
	}

	resp := map[string]interface{}{
		"responseCode":          "2005100",
		"responseMessage":       "Successful",
		"transactionStatusDesc": req.TransactionStatusDesc,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
