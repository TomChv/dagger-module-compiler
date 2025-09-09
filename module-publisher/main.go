package main

import (
	"context"
	"dagger/module-publisher/internal/dagger"
	"encoding/json"
	"fmt"

	"golang.org/x/sync/errgroup"
)

const repoRootRef = "ttl.sh/compiled-dagger-modules"

type ModulePublisher struct {
	ImageTTL string
}

func New(
	//+default="2h"
	imageTTL string,
) *ModulePublisher {
	return &ModulePublisher{
		ImageTTL: imageTTL,
	}
}

func (mp *ModulePublisher) Publish(
	ctx context.Context,
	moduleDir *dagger.Directory,
) (*dagger.Directory, error) {
	return mp.publishModuleAndItsDependencies(ctx, moduleDir.AsModule())
}

type publishedModule struct {
	ModuleName string
	Published  *dagger.Directory
}

func (mp *ModulePublisher) publishModuleAndItsDependencies(
	ctx context.Context,
	module *dagger.Module,
) (*dagger.Directory, error) {
	moduleName, err := module.Name(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get module name: %w", err)
	}

	imageRef := mp.buildImageRef(moduleName)
	runtime := module.Runtime()

	publishedRef, err := runtime.Publish(ctx, imageRef)
	if err != nil {
		return nil, fmt.Errorf("failed to publish module: %w", err)
	}

	deps, err := module.Dependencies(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get module dependencies: %w", err)
	}

	eg, gctx := errgroup.WithContext(ctx)
	publishedDeps := make([]*publishedModule, len(deps))
	for i, dep := range deps {
		i := i
		dep := dep

		eg.Go(func() error {
			depName, err := dep.Name(gctx)
			if err != nil {
				return fmt.Errorf("failed to get dependency name: %w", err)
			}

			depDir, err := mp.publishModuleAndItsDependencies(gctx, &dep)
			if err != nil {
				return fmt.Errorf("failed to compile module and its dependencies: %w", err)
			}
			publishedDeps[i] = &publishedModule{
				ModuleName: depName,
				Published:  depDir,
			}

			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		return nil, fmt.Errorf("failed to compile module and its dependencies: %w", err)
	}

	daggerJSONFile, err := mp.daggerJSONFile(moduleName, publishedRef, publishedDeps)
	if err != nil {
		return nil, fmt.Errorf("failed to create dagger.json file: %w", err)
	}

	rootPublishedDir := dag.
		Directory().
		WithFile("dagger.json", daggerJSONFile)

	for _, dep := range publishedDeps {
		rootPublishedDir = rootPublishedDir.WithDirectory(".", dep.Published)
	}

	return dag.
		Directory().
		WithDirectory(
			moduleName,
			rootPublishedDir,
		), nil
}

func (mp *ModulePublisher) buildImageRef(
	moduleName string,
) string {
	return "ttl.sh/compiled-dagger-modules-" + moduleName + ":" + mp.ImageTTL
}

type daggerJSONSDK struct {
	Source string                 `json:"source"`
	Config map[string]interface{} `json:"config"`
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

func (mp *ModulePublisher) daggerJSONFile(
	moduleName string,
	ref string,
	dependencies []*publishedModule,
) (*dagger.File, error) {
	daggerJson := daggerJSON{
		Name:          moduleName,
		EngineVersion: "v0.18.17",
		SDK: daggerJSONSDK{
			Source: "github.com/TomChv/dagger-module-compiler/module-wrapper",
			Config: map[string]interface{}{
				"moduleImageRef": ref,
			},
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
