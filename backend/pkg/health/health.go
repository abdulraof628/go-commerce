package health

import (
	"encoding/json"
	"net/http"
)

type Status struct {
	Service string `json:"service"`
	Status  string `json:"status"`
	Version string `json:"version"`
}

func Handler(service, version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(Status{
			Service: service,
			Status:  "healthy",
			Version: version,
		})
	}
}
