package response

import (
	"encoding/json"
	"net/http"
)

// Struktur Meta standar
type webResponse struct {
	Status  bool        `json:"status"`
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// Helper untuk Response Sukses
func Success(w http.ResponseWriter, code int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	// Jika data nil, kita ubah jadi empty array interface{} agar di JSON jadi []
	// atau biarkan null tergantung selera. Di sini saya set default nil.
	if data == nil {
		data = nil
	}

	resp := webResponse{
		Status:  true,
		Code:    code,
		Message: message,
		Data:    data,
	}

	json.NewEncoder(w).Encode(resp)
}

func ErrorWithData(w http.ResponseWriter, code int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	if data == nil {
		data = nil
	}

	resp := webResponse{
		Status:  false,
		Code:    code,
		Message: message,
		Data:    data,
	}

	json.NewEncoder(w).Encode(resp)
}

// Helper untuk Response Error
func Error(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	resp := webResponse{
		Status:  false,
		Code:    code,
		Message: message,
		Data:    nil,
	}

	json.NewEncoder(w).Encode(resp)
}