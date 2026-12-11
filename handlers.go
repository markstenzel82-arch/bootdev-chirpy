package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func (cfg *apiConfig) showMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	output_html := fmt.Sprintf("<html><body><h1>Welcome, Chirpy Admin</h1><p>Chirpy has been visited %d times!</p></body></html>", cfg.fileserverHits.Load())
	w.Write([]byte(output_html))
}

func (cfg *apiConfig) resetMetrics(w http.ResponseWriter, r *http.Request) {
	cfg.fileserverHits.Store(0)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func checkReadiness(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func checkChirp(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	type body struct {
		Body string `json:"body"`
	}
	type errorResponse struct {
		Error string `json:"error"`
	}
	type validResponse struct {
		Valid bool `json:"valid"`
	}

	decoder := json.NewDecoder(r.Body)
	request_body := body{}
	err := decoder.Decode(&request_body)
	if err != nil {
		w.WriteHeader(500)

		returnVal := errorResponse{
			Error: "Something went wrong",
		}

		dat, err := json.Marshal(returnVal)
		if err != nil {
			return
		}
		w.Write(dat)
		return
	}

	valid := true

	if len(request_body.Body) > 140 {
		valid = false
	}

	if valid {
		returnVal := validResponse{Valid: true}
		dat, err := json.Marshal(returnVal)
		if err != nil {
			w.WriteHeader(500)
			return
		}
		w.WriteHeader(200)
		w.Write(dat)
	} else {
		returnVal := errorResponse{
			Error: "Chirp is too long",
		}

		dat, err := json.Marshal(returnVal)
		if err != nil {
			return
		}
		w.Write(dat)
		return
	}
}
