package main

import (
	"fmt"
	"os"

	"exercise/internal/platform/httpapi"

	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
)

func printOpenAPI() error {
	api := humachi.New(chi.NewRouter(), httpapi.Config())
	registerOperations(api, setupApplication(nil))

	spec, err := api.OpenAPI().YAML()
	if err != nil {
		return fmt.Errorf("marshal openapi spec: %w", err)
	}
	if _, err := os.Stdout.Write(spec); err != nil {
		return fmt.Errorf("write openapi spec: %w", err)
	}
	return nil
}
