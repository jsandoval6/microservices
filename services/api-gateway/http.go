package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"ride-sharing/shared/contracts"
)

func handleTripPreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var reqBody previewTripRequest

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	defer r.Body.Close()

	//validation of request body can be added here
	if reqBody.UserId == "" {
		http.Error(w, "UserID is required", http.StatusBadRequest)
		return
	}

	// marshal request body
	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	//TODO: call trip service
	res, err := http.Post("http://trip-service:8083/preview", "application/json", bytes.NewBuffer(jsonBody))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Println("Trip service response body:", string(body))

	response := contracts.APIResponse{
		Data: json.RawMessage(body),
	}

	writejson(w, res.StatusCode, response)
}
