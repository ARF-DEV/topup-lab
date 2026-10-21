// Package rest
package rest

import (
	"errors"
	"net/http"
	"reflect"

	"github.com/go-chi/chi/v5"
)

func Register(r chi.Router) (err error) {
	rT := reflect.TypeOf(r)
	if rT.Kind() != reflect.Pointer {
		return errors.New("r must be a pointer to a chi.Router implementation")
	}

	r.Get("/hello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("Hello world\n"))
	})
	r.Get("/orders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotImplemented)
		_, _ = w.Write([]byte{})
	})
	r.Post("/orders", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotImplemented)
		_, _ = w.Write([]byte{})
	})
	return
}
