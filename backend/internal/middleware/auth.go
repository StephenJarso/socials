package middleware

import (
	"context"
	"net/http"
	"social-network/services"
)

type AuthMiddleware struct {
	AuthService *services.AuthService
}