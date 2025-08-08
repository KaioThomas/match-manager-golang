package utils

import (
	"encoding/json"
	"net/http"
	"time"
)

type ErrorResponse struct {
	Timestamp int64 `json:"timestamp"`
	StatusCode int `json:"statusCode"`
	Message string `json:"message"`
}

func HttpErrorResponse(httpResponseWriter http.ResponseWriter, message string, status int) {
	errorResponse := ErrorResponse{
		Timestamp: time.Now().Unix(),
		StatusCode: status,
		Message: message}

	errorResponseJson, error := json.Marshal(errorResponse)
	
	if error != nil {
		http.Error(httpResponseWriter, "", http.StatusInternalServerError)
		return
	}
	http.Error(httpResponseWriter, string(errorResponseJson), status)
}