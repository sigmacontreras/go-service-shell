package httputils

import "net/http"

// HandlerFunc is the function signature registered by name and invoked by the registry.
type HandlerFunc func(w http.ResponseWriter, r *http.Request)
