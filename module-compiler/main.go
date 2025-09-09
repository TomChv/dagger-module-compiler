package main

import (
	"context"
	"dagger/module-compiler/internal/dagger"
	"fmt"
	"path/filepath"
)

type ModuleCompiler struct {
	OutputDirRoot string
}

func New(
	//+default="/modules"
	outputDirRoot string,
) *ModuleCompiler {
	return &ModuleCompiler{
		OutputDirRoot: outputDirRoot,
	}
}

func (mc *ModuleCompiler) Compile(
	ctx context.Context,
	moduleDir *dagger.Directory,
) (*dagger.Directory, error) {
	module := moduleDir.AsModule()

	moduleName, err := module.Name(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get module name: %w", err)
	}

	runtimeCtr := module.Runtime().AsTarball()

	return dag.
		Directory().
		WithDirectory(
			filepath.Join(mc.OutputDirRoot, moduleName),
			dag.Directory().WithFile("module.tar.gz", runtimeCtr),
		), nil
}
