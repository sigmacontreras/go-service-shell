package registry

import (
	"net/http"

	"github.com/sigmacontreras/go-service-shell/internal/middleware"
	"github.com/sigmacontreras/go-service-shell/internal/models"
	"github.com/sigmacontreras/go-service-shell/pkg/httputils"
)

// Registry struct
type Registry struct {
	handlers map[string]httputils.HandlerFunc
}

// NewRegistry creates a new registry
func NewRegistry() *Registry {
	return &Registry{
		handlers: make(map[string]httputils.HandlerFunc),
	}
}

// Register adds a new handler
func (r *Registry) Register(name string, h httputils.HandlerFunc) {
	r.handlers[name] = h
}

// Handle processes the request
func (r *Registry) Handle(hw http.ResponseWriter, hr *http.Request) {
	ctx := middleware.Middleware(r.handlers, hr)
	name, ok := ctx.Value(models.NameKey).(string)
	if ok && name != "unknown" {
		h := r.handlers[name]
		h(hw, hr.WithContext(ctx))
	} else {
		http.Error(hw, "Not found", http.StatusNotFound)
	}
}
