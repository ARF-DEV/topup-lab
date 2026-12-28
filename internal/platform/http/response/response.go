package response

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/arf-dev/topup-lab/internal/platform/logging"
)

type ResponseCode string

const (
	OK            ResponseCode = "OK"
	Accepted      ResponseCode = "Accepted"
	Created       ResponseCode = "Created"
	BadRequest    ResponseCode = "Bad Request"
	InternalError ResponseCode = "Internal Error"
	Conflict      ResponseCode = "Conflict"
)

type apiError struct {
	code    ResponseCode
	message string
}

func (e apiError) Error() string {
	return fmt.Sprintf("error: %s, status: %s", e.message, e.code)
}

func NewError(code ResponseCode, message string) error {
	return apiError{
		code:    code,
		message: message,
	}
}

type Response struct {
	Code    ResponseCode `json:"code"`
	Message string       `json:"message"`
	Data    any          `json:"data"`
}

func Send(w http.ResponseWriter, code ResponseCode, message string, data any) {
	response := Response{code, message, data}
	send(w, response)
}

func SendError(w http.ResponseWriter, err error) {
	response := Response{}
	var apiErr apiError
	if errors.As(err, &apiErr) {
		response.Message = apiErr.message
		response.Code = apiErr.code
	} else {
		logging.Logger.Error().Err(err).Msg("response: unclassified error")
		response.Message = string(InternalError)
		response.Code = InternalError
	}

	send(w, response)
}

func send(w http.ResponseWriter, resp Response) {
	w.Header().Set("Content-Type", "application/json")
	statusCode, ok := codeMap[resp.Code]
	if ok {
		w.WriteHeader(statusCode)
	} else {
		logging.Logger.Warn().Str("code", string(resp.Code)).Msg("response: unhandled response code")
		w.WriteHeader(http.StatusInternalServerError)
		resp.Code = InternalError
	}

	j, _ := json.Marshal(resp)
	if _, err := w.Write(j); err != nil {
		logging.Logger.Error().Err(err).Msg("response: write body")
	}
}

var codeMap = map[ResponseCode]int{
	InternalError: http.StatusInternalServerError,
	OK:            http.StatusOK,
	Accepted:      http.StatusAccepted,
	BadRequest:    http.StatusBadRequest,
	Created:       http.StatusCreated,
	Conflict:      http.StatusConflict,
}
