package response

import (
	"encoding/json"
	"net/http"
)

type APIRespons struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(w http.ResponseWriter, code int, msg string, data interface{}) {
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(APIRespons{
		Status: "success",
		Message: msg,
		Data: data,
	})
}
func Error(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(APIRespons{
		Status: "error",
		Message: msg,
	})
}
