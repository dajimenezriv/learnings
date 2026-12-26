package httpapi

import "github.com/danielgtaylor/huma/v2"

const bearerScheme = "bearer"

func Config() huma.Config {
	cfg := huma.DefaultConfig("Participants API", "1.0.0")
	// Drop the `$schema` field in response bodies.
	cfg.CreateHooks = nil
	cfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		bearerScheme: {Type: "http", Scheme: bearerScheme, BearerFormat: "JWT"},
	}
	cfg.Security = []map[string][]string{{bearerScheme: {}}}
	return cfg
}
