package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

type JWKS struct {
	Keys []JWK `json:"keys"`
}

type JWK struct {
	Kty string   `json:"kty"`
	Use string   `json:"use"`
	Kid string   `json:"kid"`
	X5c []string `json:"x5c"`
}

type GatewayValidator struct {
	tenantID  string
	clientID  string
	jwks      *JWKS
	jwksMutex sync.RWMutex
	lastFetch time.Time
}

func NewGatewayValidator(tenantID, clientID string) *GatewayValidator {
	return &GatewayValidator{
		tenantID: tenantID,
		clientID: clientID,
	}
}

func (v *GatewayValidator) getSigningKey(kid string) (interface{}, error) {
	if v.jwks == nil || time.Since(v.lastFetch) > time.Hour {
		if err := v.fetchJWKS(); err != nil {
			return nil, err
		}
	}

	v.jwksMutex.RLock()
	defer v.jwksMutex.RUnlock()

	for _, key := range v.jwks.Keys {
		if key.Kid == kid {
			cert := "-----BEGIN CERTIFICATE-----\n" + key.X5c[0] + "\n-----END CERTIFICATE-----"
			return jwt.ParseRSAPublicKeyFromPEM([]byte(cert))
		}
	}
	return nil, fmt.Errorf("signing key not found")
}

func (v *GatewayValidator) fetchJWKS() error {
	jwksURL := fmt.Sprintf("https://login.microsoftonline.com/%s/discovery/v2.0/keys", v.tenantID)
	resp, err := http.Get(jwksURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var jwks JWKS
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return err
	}

	v.jwksMutex.Lock()
	defer v.jwksMutex.Unlock()
	v.jwks = &jwks
	v.lastFetch = time.Now()
	return nil
}

func (v *GatewayValidator) ValidateGatewayToken(tokenString string) (*jwt.Token, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		kid, ok := token.Header["kid"].(string)
		if !ok {
			return nil, fmt.Errorf("kid header not found")
		}
		return v.getSigningKey(kid)
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// Validate audience
		aud, ok := claims["aud"].(string)
		if !ok || aud != v.clientID {
			return nil, fmt.Errorf("invalid audience")
		}

		// Validate issuer
		iss, ok := claims["iss"].(string)
		expectedISS := fmt.Sprintf("https://login.microsoftonline.com/%s/v2.0", v.tenantID)
		if !ok || iss != expectedISS {
			return nil, fmt.Errorf("invalid issuer")
		}

		// Validate expiration
		if exp, ok := claims["exp"].(float64); ok {
			if time.Unix(int64(exp), 0).Before(time.Now()) {
				return nil, fmt.Errorf("token expired")
			}
		} else {
			return nil, fmt.Errorf("exp claim not found")
		}

		return token, nil
	}

	return nil, fmt.Errorf("invalid token")
}

func (v *GatewayValidator) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, `{"error": "Authorization header required"}`, http.StatusUnauthorized)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			http.Error(w, `{"error": "Authorization header must be: Bearer {token}"}`, http.StatusUnauthorized)
			return
		}

		tokenString := parts[1]
		token, err := v.ValidateGatewayToken(tokenString)
		if err != nil {
			http.Error(w, `{"error": "Invalid token: `+err.Error()+`"}`, http.StatusForbidden)
			return
		}

		ctx := context.WithValue(r.Context(), "gatewayToken", token)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
