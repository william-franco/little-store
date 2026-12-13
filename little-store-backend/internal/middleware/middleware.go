// Package middleware reúne CORS, log de acesso e autenticação JWT.
package middleware

import (
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/cors"

	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/william-franco/little-store-backend/internal/auth"
	"github.com/william-franco/little-store-backend/internal/config"
	"github.com/william-franco/little-store-backend/internal/httputil"
)

// NewLogger cria o logger slog a partir de LOG_FORMAT (json|text).
func NewLogger(format string) *slog.Logger {
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	var h slog.Handler = slog.NewTextHandler(os.Stdout, opts)
	if strings.EqualFold(format, "json") {
		h = slog.NewJSONHandler(os.Stdout, opts)
	}
	return slog.New(h)
}

// AccessLog registra uma linha estruturada por requisição.
func AccessLog(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := chimw.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)
			log.Info("access",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", ww.Status()),
				slog.Int64("duration_ms", time.Since(start).Milliseconds()),
				slog.Int("bytes", ww.BytesWritten()),
				slog.String("request_id", chimw.GetReqID(r.Context())),
				slog.String("remote_addr", r.RemoteAddr),
			)
		})
	}
}

// CORS aplica a política: development aceita qualquer origem; demais usam CORS_ALLOWED_ORIGINS.
func CORS(cfg config.Config) func(http.Handler) http.Handler {
	origins := []string{"*"}
	if !cfg.IsDevelopment() {
		origins = parseOrigins(cfg.CORSAllowedOrigins)
	}
	return cors.Handler(cors.Options{
		AllowedOrigins:   origins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		AllowCredentials: false,
		MaxAge:           300,
	})
}

// RequireAuth exige um Bearer token válido e injeta o ID do usuário no contexto.
func RequireAuth(tokens *auth.Tokens) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			raw, found := strings.CutPrefix(header, "Bearer ")
			if !found || raw == "" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			userID, err := tokens.ParseAccess(strings.TrimSpace(raw))
			if err != nil {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r.WithContext(auth.WithUserID(r.Context(), userID)))
		})
	}
}

// UserUnauthorized responde 401 quando o contexto não tem usuário autenticado.
func UserUnauthorized(w http.ResponseWriter) {
	httputil.WriteError(w, http.StatusUnauthorized, "Unauthorized.")
}

func parseOrigins(s string) []string {
	var origins []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			origins = append(origins, p)
		}
	}
	return origins
}
