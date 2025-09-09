package main

import (
	"context"
	"dagger/module-compiler/internal/dagger"
	"encoding/json"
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

	daggerJsonFile, err := mc.daggerJSONFile(moduleName)
	if err != nil {
		return nil, fmt.Errorf("failed to create dagger.json file: %w", err)
	}

	return dag.
		Directory().
		WithDirectory(
			filepath.Join(mc.OutputDirRoot, moduleName),
			dag.Directory().
				WithFile("module.tar.gz", runtimeCtr).
				WithFile("dagger.json", daggerJsonFile),
		), nil
}

func (mc *ModuleCompiler) daggerJSONFile(moduleName string) (*dagger.File, error) {
	daggerJson := struct {
		Name          string `json:"name"`
		EngineVersion string `json:"engineVersion"`
		Sdk           struct {
			Source string `json:"source"`
		}
	}{
		Name:          moduleName,
		EngineVersion: "v0.18.17",
		Sdk: struct {
			Source string `json:"source"`
		}{
			Source: "github.com/TomChv/dagger-module-compiler/module-wrapper",
		},
	}

	content, err := json.Marshal(daggerJson)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal dagger.json: %w", err)
	}

	return dag.
		Directory().
		WithNewFile(
			"dagger.json",
			string(content),
		).File("dagger.json"), nil
}
