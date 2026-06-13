package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
)

type PreviewRequest struct {
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
}

type Route struct {
	Origin      string   `json:"origin"`
	Destination string   `json:"destination"`
	Steps       []string `json:"steps"`
	DistanceKm  float64  `json:"distance_km"`
}

func GetRoute(origin, destination string) Route {
	return Route{
		Origin:      origin,
		Destination: destination,
		Steps:       []string{origin, "Highway A1", "Exit 42", destination},
		DistanceKm:  127.5,
	}
}

func tripServiceHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != "/preview" {
		http.NotFound(w, r)
		return
	}
	var req PreviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	route := GetRoute(req.Origin, req.Destination)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(route)
}

func apiGatewayHandler(tripServiceURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/trip/preview" {
			http.NotFound(w, r)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		resp, err := http.Post(tripServiceURL+"/preview", "application/json", bytes.NewReader(body))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	}
}

func main() {
	tripService := httptest.NewServer(http.HandlerFunc(tripServiceHandler))
	defer tripService.Close()

	gateway := httptest.NewServer(apiGatewayHandler(tripService.URL))
	defer gateway.Close()

	reqBody, _ := json.Marshal(PreviewRequest{Origin: "Berlin", Destination: "Munich"})
	resp, err := http.Post(gateway.URL+"/trip/preview", "application/json", bytes.NewReader(reqBody))
	if err != nil {
		log.Fatalf("user request failed: %v", err)
	}
	defer resp.Body.Close()

	var route Route
	if err := json.NewDecoder(resp.Body).Decode(&route); err != nil {
		log.Fatalf("decode route: %v", err)
	}

	fmt.Printf("User received route: %s -> %s (%.1f km)\n", route.Origin, route.Destination, route.DistanceKm)
	fmt.Printf("Steps: %v\n", route.Steps)
}
