package main

import (
	"context"
	"dagger/module-compiler/internal/dagger"
	"encoding/json"
	"fmt"

	"golang.org/x/sync/errgroup"
)

type ModuleCompiler struct{}

func (mc *ModuleCompiler) Compile(
	ctx context.Context,
	moduleDir *dagger.Directory,
) (*dagger.Directory, error) {
	return mc.compileModuleAndItsDependencies(ctx, moduleDir.AsModule())
}

type compiledModule struct {
	ModuleName string
	Compiled   *dagger.Directory
}

func (mc *ModuleCompiler) compileModuleAndItsDependencies(
	ctx context.Context,
	module *dagger.Module,
) (*dagger.Directory, error) {
	moduleName, err := module.Name(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get module name: %w", err)
	}

	runtimeCtr := module.Runtime().AsTarball()

	deps, err := module.Dependencies(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get module dependencies: %w", err)
	}

	eg, gctx := errgroup.WithContext(ctx)
	compiledDeps := make([]*compiledModule, len(deps))
	for i, dep := range deps {
		i := i
		dep := dep

		eg.Go(func() error {
			depName, err := dep.Name(gctx)
			if err != nil {
				return fmt.Errorf("failed to get dependency name: %w", err)
			}

			depDir, err := mc.compileModuleAndItsDependencies(gctx, &dep)
			if err != nil {
				return fmt.Errorf("failed to compile module and its dependencies: %w", err)
			}
			compiledDeps[i] = &compiledModule{
				ModuleName: depName,
				Compiled:   depDir,
			}

			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		return nil, fmt.Errorf("failed to compile module and its dependencies: %w", err)
	}

	daggerJsonFile, err := mc.daggerJSONFile(moduleName, compiledDeps)
	if err != nil {
		return nil, fmt.Errorf("failed to create dagger.json file: %w", err)
	}

	rootCompiledDir := dag.Directory().
		WithFile("module.tar.gz", runtimeCtr).
		WithFile("dagger.json", daggerJsonFile)

	for _, dep := range compiledDeps {
		rootCompiledDir = rootCompiledDir.WithDirectory(".", dep.Compiled)
	}

	return dag.
		Directory().
		WithDirectory(
			moduleName,
			rootCompiledDir,
		), nil
}

type daggerJSONSDK struct {
	Source string `json:"source"`
}

type daggerJSONDependency struct {
	Name   string `json:"name"`
	Source string `json:"source"`
}

type daggerJSON struct {
	Name          string                 `json:"name"`
	EngineVersion string                 `json:"engineVersion"`
	SDK           daggerJSONSDK          `json:"sdk"`
	Dependencies  []daggerJSONDependency `json:"dependencies"`
}

func (mc *ModuleCompiler) daggerJSONFile(
	moduleName string,
	dependencies []*compiledModule,
) (*dagger.File, error) {
	daggerJson := daggerJSON{
		Name:          moduleName,
		EngineVersion: "v0.18.17",
		SDK: daggerJSONSDK{
			Source: "github.com/TomChv/dagger-module-compiler/module-wrapper",
		},
		Dependencies: make([]daggerJSONDependency, len(dependencies)),
	}

	for i, dep := range dependencies {
		daggerJson.Dependencies[i] = daggerJSONDependency{
			Name:   dep.ModuleName,
			Source: "./" + dep.ModuleName,
		}
	}

	content, err := json.MarshalIndent(daggerJson, "", "  ")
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
