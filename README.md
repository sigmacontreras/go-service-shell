# go-service-shell

Shell of a Go HTTP service.

```
cmd/server                         entry
internal/registry                  registry, register, dispatch
internal/middleware                path value onto context
internal/inbound                   call that returns an outbound option
internal/models                    inbound and outbound types
pkg/database                       sqlite
pkg/options                        Some / None
pkg/httputils                      JSON responses
```

Register handlers in `internal/registry/registry.go`. The route is `GET /api/v1/{name}`.
