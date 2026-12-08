package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/netip"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5/middleware"
)

// StatusClientClosedRequest is nginx's non-standard status for a client that
// disconnected before getting a response. Nobody receives it; it's for the logs.
const StatusClientClosedRequest = 499

func Error(ctx context.Context, err error) huma.StatusError {
	switch {
	case errors.Is(err, context.Canceled):
		return huma.NewError(StatusClientClosedRequest, "client closed request")
	case errors.Is(err, context.DeadlineExceeded):
		return huma.Error504GatewayTimeout("request timed out")
	default:
		slog.ErrorContext(ctx, "unexpected error", "err", err)
		return huma.Error500InternalServerError("internal server error")
	}
}

// clientKey identifies a client for rate limiting. IPv6 clients are grouped by
// their /64, since a single user usually controls the whole prefix.
func clientKey(r *http.Request) string {
	addr := middleware.GetClientIPAddr(r.Context())
	if !addr.IsValid() {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			return r.RemoteAddr
		}
		if addr, err = netip.ParseAddr(ip); err != nil {
			return ip
		}
		addr = addr.Unmap()
	}
	if addr.Is4() {
		return addr.String()
	}
	prefix, err := addr.Prefix(64)
	if err != nil {
		return addr.String()
	}
	return prefix.String()
}
