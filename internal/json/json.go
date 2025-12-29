package json

import (
	"encoding/json"
	"net/http"
)

func Write(w http.ResponseWriter, statusCode int, responseData any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(responseData)
}

func Read(r *http.Request, data any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // remove do payload os campos que não estão mapeados.

	return decoder.Decode(data)
}
