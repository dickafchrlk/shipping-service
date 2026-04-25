package domain

import "time"

type Location struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type Courier struct {
	ID           string   `json:"courier_id"`
	Name         string   `json:"name"`
	Zone         string   `json:"zone"`
	IsAvailable  bool     `json:"is_available"`
	CurrentLoc   Location `json:"current_location"` // Data dari MongoDB
}

type DispatchResult struct {
	OrderID          string   `json:"order_id"`
	CourierID        string   `json:"courier_id"`
	RouteInstruction string   `json:"route_instruction"`
	Status           string   `json:"status"`
	Timestamp        time.Time `json:"timestamp"`
}