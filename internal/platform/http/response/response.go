package response

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type ResponseCode string

const (
	OK            ResponseCode = "OK"
	Accepted      ResponseCode = "Accepted"
	BadRequest    ResponseCode = "Bad Request"
	InternalError ResponseCode = "Internal Error"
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

type response struct {
	Code    ResponseCode `json:"code"`
	Message string       `json:"message"`
	Data    any          `json:"data"`
}

func Send(w http.ResponseWriter, code ResponseCode, message string, data any) {
	response := response{code, message, data}
	send(w, response)
}

func SendError(w http.ResponseWriter, err error) {
	response := response{}
	switch e := err.(type) {
	case apiError:
		response.Message = e.message
		response.Code = e.code
	default:
		response.Message = e.Error()
		response.Code = InternalError
	}

	send(w, response)
}

func send(w http.ResponseWriter, resp response) {
	j, err := json.Marshal(resp)
	// TODO: log / trace error
	if err != nil {
		log.Printf("%v", err)
	}

	// TODO: map ResponseCode to statusCode
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(j); err != nil {
		log.Printf("%v", err)
	}
}
