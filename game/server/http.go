package server

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/time/rate"

	"github.com/sundaram2021/tilewars/game/metrics"
	"github.com/sundaram2021/tilewars/game/postgres"
)

type Server struct {
	Store         postgres.Store
	hub           hub
	timings       metrics.ClaimTimes
	afterSnapshot func()
}

func (s *Server) authenticate(r *http.Request) (string, postgres.Player, error) {
	cookie, err := r.Cookie("tw")
	if err != nil {
		return "", postgres.Player{}, err
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	p, err := s.Store.Guest(ctx, cookie.Value, false)
	return cookie.Value, p, err
}

func (s *Server) Handler(secure bool) http.Handler {
	mux := http.NewServeMux()
	guests := rate.NewLimiter(20, 150)
	mux.HandleFunc("POST /session", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Tilewars") != "play" {
			http.Error(w, "Forbidden", 403)
			return
		}
		_, _, err := s.authenticate(r)
		if errors.Is(err, http.ErrNoCookie) || errors.Is(err, pgx.ErrNoRows) {
			if !guests.Allow() {
				http.Error(w, "Try again", 429)
				return
			}
			token := rand.Text()
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()
			_, err = s.Store.Guest(ctx, token, true)
			if err == nil {
				http.SetCookie(w, &http.Cookie{Name: "tw", Value: token, Path: "/", HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: 86400 * 90})
			}
		}
		if err != nil {
			http.Error(w, "Try again", 503)
			return
		}
		w.WriteHeader(204)
	})
	mux.HandleFunc("GET /ws", s.socket)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if s.Store.DB.Ping(ctx) != nil {
			http.Error(w, "Database unavailable", 503)
			return
		}
		w.WriteHeader(200)
	})
	mux.Handle("GET /", assets(http.Dir("web/dist")))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self' wss:; frame-ancestors 'none'; base-uri 'none'")
		mux.ServeHTTP(w, r)
	})
}

func assets(root http.FileSystem) http.Handler {
	files := http.FileServer(root)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		policy := "no-store"
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			policy = "public, max-age=31536000, immutable"
		}
		w.Header().Set("Cache-Control", policy)
		files.ServeHTTP(w, r)
	})
}
