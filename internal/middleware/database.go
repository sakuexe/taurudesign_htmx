package middleware

import (
	"context"
	"database/sql"
	"net/http"
	database "github.com/sakuexe/taurudesign/internal/queries"
)

type ContextKey string

const DbContextKey ContextKey = "middleware.database"
const QueriesContextKey ContextKey = "middleware.database.queries"

func Database(db *sql.DB, queries *database.Queries) Middleware {
  // add another layer of closure, so that we can pass custom parameters
  // to the middleware in the middleware.Stack function
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// create a new context value based on the original request
			// but including the database variable
			ctx := context.WithValue(r.Context(), DbContextKey, db)
			ctx = context.WithValue(ctx, QueriesContextKey, queries)
			// include the new context in the http.request.Context
			req := r.WithContext(ctx)

			next.ServeHTTP(w, req)
		})
	}
}
