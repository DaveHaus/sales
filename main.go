package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type SaleRequest struct {
	Quantity int    `json:"quantity"`
	Buyer    string `json:"buyer"`
	Time     string `json:"time"`
}

type SaleResponse struct {
	Message string `json:"message"`
	Sale    SaleRequest `json:"sale"`
}

func salesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var sale SaleRequest
	if err := json.NewDecoder(r.Body).Decode(&sale); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	sale.Time = time.Now().UTC().Format(time.RFC3339)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(SaleResponse{Message: "sale recorded", Sale: sale})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func main() {
	http.HandleFunc("/sales", salesHandler)
	http.HandleFunc("/health", healthHandler)
	log.Println("sales-service listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
