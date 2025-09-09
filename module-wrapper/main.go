package main

import (
	"context"
	"dagger/module-wrapper/internal/dagger"
	"fmt"
)

type ModuleWrapper struct{}

func (m *ModuleWrapper) ModuleRuntime(
	ctx context.Context,
	modSource *dagger.ModuleSource,
	introspectionJSON *dagger.File,
) (*dagger.Container, error) {
	moduleRootPath, err := modSource.SourceRootSubpath(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get module root path: %w", err)
	}

	moduleTar := modSource.ContextDirectory().Directory(moduleRootPath).File("module.tar.gz")

	return dag.Container().Import(moduleTar), nil
}
