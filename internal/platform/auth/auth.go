package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/danielgtaylor/huma/v2"
)

var ErrNotAccessToken = errors.New("auth: not an access token")

type Claims struct {
	Subject  string   `json:"sub"`
	Username string   `json:"username"`
	ClientID string   `json:"client_id"`
	Scope    string   `json:"scope"`
	Groups   []string `json:"cognito:groups"`
	TokenUse string   `json:"token_use"`
}

type Verifier struct {
	v *oidc.IDTokenVerifier
}

func NewVerifier(ctx context.Context, issuer, jwksURL string) *Verifier {
	// The JWKS URL is separate from the issuer: locally the keys are served by
	// MiniStack while the tokens carry the real Cognito issuer.
	keys := oidc.NewRemoteKeySet(ctx, jwksURL)
	return &Verifier{v: oidc.NewVerifier(issuer, keys, &oidc.Config{
		// Cognito access tokens have no `aud`: the client is in `client_id`.
		SkipClientIDCheck:    true,
		SupportedSigningAlgs: []string{oidc.RS256},
	})}
}

func (v *Verifier) Verify(ctx context.Context, raw string) (Claims, error) {
	token, err := v.v.Verify(ctx, raw)
	if err != nil {
		return Claims{}, fmt.Errorf("verify token: %w", err)
	}
	var c Claims
	if err := token.Claims(&c); err != nil {
		return Claims{}, fmt.Errorf("decode claims: %w", err)
	}
	// ID tokens are signed with the same keys, but only access tokens grant API access.
	if c.TokenUse != "access" {
		return Claims{}, ErrNotAccessToken
	}
	return c, nil
}

type claimsKey struct{}

func FromContext(ctx context.Context) (Claims, bool) {
	c, ok := ctx.Value(claimsKey{}).(Claims)
	return c, ok
}

func Middleware(api huma.API, v *Verifier) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		raw, ok := strings.CutPrefix(ctx.Header("Authorization"), "Bearer ")
		if !ok {
			unauthorized(api, ctx, errors.New("missing bearer token"))
			return
		}
		claims, err := v.Verify(ctx.Context(), raw)
		if err != nil {
			unauthorized(api, ctx, err)
			return
		}
		next(huma.WithValue(ctx, claimsKey{}, claims))
	}
}

func unauthorized(api huma.API, ctx huma.Context, reason error) {
	slog.InfoContext(ctx.Context(), "unauthenticated request", "reason", reason)
	ctx.SetHeader("WWW-Authenticate", "Bearer")
	if err := huma.WriteErr(api, ctx, http.StatusUnauthorized, "missing or invalid bearer token"); err != nil {
		slog.ErrorContext(ctx.Context(), "write unauthorized response", "err", err)
	}
}
