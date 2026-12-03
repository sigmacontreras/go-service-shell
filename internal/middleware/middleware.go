package middleware

import (
	"context"
	"net/http"

	"github.com/sigmacontreras/go-service-shell/internal/models"
	"github.com/sigmacontreras/go-service-shell/pkg/httputils"
	"github.com/sigmacontreras/go-service-shell/pkg/options"
)

func Middleware(h map[string]httputils.HandlerFunc, r *http.Request) context.Context {
	name := options.Some(r.PathValue("name"))

	ctx := r.Context()

	if name.IsSome() {
		ctx = context.WithValue(ctx, models.NameKey, options.UnwrapOrIf(name, "", "unknown"))
	}
	return ctx
}
