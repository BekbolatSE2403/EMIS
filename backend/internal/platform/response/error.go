package response

import "net/http"

type ErrorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId"`
}

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

func Error(w http.ResponseWriter, status int, code, message, requestID string) {
	body := ErrorResponse{
		Error: ErrorBody{
			Code:      code,
			Message:   message,
			RequestID: requestID,
		},
	}

	JSON(w, status, body)
}
