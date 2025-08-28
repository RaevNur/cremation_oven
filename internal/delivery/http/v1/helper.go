package v1

import (
	"encoding/json"
	"net/http"
)

func writeResponse(w http.ResponseWriter, v interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	data, _ := json.Marshal(v)
	_, _ = w.Write(data)
}
