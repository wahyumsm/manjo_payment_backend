package handlers

import (
	"encoding/json"
	"manjo-payment/config"
	"manjo-payment/utils"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

type GenerateQRRequest struct {
	MerchantID             string  `json:"merchant_id"`
	AmountTrxID            string  `json:"amount_trx_id"`
	ReferenceNumber        string  `json:"reference_number"`
	PartnerReferenceNumber string  `json:"partner_reference_number"`
	Amount                 float64 `json:"amount"`
	Signature              string  `json:"signature"`
}

func GenerateQRHandler(w http.ResponseWriter, r *http.Request) {
	var req GenerateQRRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	secret := "MY_SECRET_KEY"
	message := req.MerchantID + req.AmountTrxID + req.ReferenceNumber + strconv.FormatFloat(req.Amount, 'f', 2, 64)
	if !utils.ValidateSignature(secret, message, req.Signature) {
		http.Error(w, "Unauthorized - Invalid Signature", http.StatusUnauthorized)
		return
	}

	if req.Amount <= 0 {
		http.Error(w, "Amount must be greater than 0", http.StatusBadRequest)
		return
	}

	newReference := "A0000000" + strconv.Itoa(rand.Intn(9999))

	_, err := config.DB.Exec(`
		INSERT INTO transactions 
		(merchant_id, amount_trx_id, partner_reference_number, reference_number, amount, status, transaction_date) 
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		req.MerchantID, req.AmountTrxID, req.PartnerReferenceNumber, newReference, req.Amount, "PENDING", time.Now())
	if err != nil {
		http.Error(w, "DB Error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	resp := map[string]interface{}{
		"responseCode":           "2004700",
		"responseMessage":        "Successful",
		"referenceNo":            newReference,
		"partnerReferenceNumber": req.PartnerReferenceNumber,
		"qrContent":              "00020101021226620015ID.CO.MANJO.WWW...",
		"status":                 "SUCCESS",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
