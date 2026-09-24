package middlewares

import (
	"net/http"
	"restapi/pkg/utils"
	"strings"
)

func MiddlewaresExcludePaths(middleware utils.Middleware, excludedPaths ...string) utils.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			for _, path := range excludedPaths {
				if strings.HasPrefix(r.URL.Path, path) {
					next.ServeHTTP(w, r)
					return
				}
			}
			middleware(next).ServeHTTP(w, r)
		})
	}
}
