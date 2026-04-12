package middleware

import (
	"log"
	"net/http"
	"runtime/debug"
	"taskflow/internal/utils"
)

func RecoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		defer func() {
			if rec := recover(); rec != nil {

				log.Printf("PANIC: %v\nSTACK:\n%s", rec, debug.Stack())

				utils.Error(w, http.StatusInternalServerError, "internal server error", nil)
			}
		}()

		next.ServeHTTP(w, r)
	})
}
