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
	switch e := err.(type) {
	case apiError:
		response.Message = e.message
		response.Code = e.code
	default:
		log.Printf("unclassified error detected: %v", e.Error())
		response.Message = string(InternalError)
		response.Code = InternalError
	}

	send(w, response)
}

func send(w http.ResponseWriter, resp Response) {
	statusCode, ok := codeMap[resp.Code]
	if ok {
		w.WriteHeader(statusCode)
	} else {
		log.Printf("[response][send] : unhandled response code %s\n", resp.Code)
		w.WriteHeader(http.StatusInternalServerError)
		resp.Code = InternalError
	}

	j, _ := json.Marshal(resp)
	if _, err := w.Write(j); err != nil {
		log.Printf("%v", err)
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
