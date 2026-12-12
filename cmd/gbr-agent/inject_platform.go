package main

import "github.com/LinespottingPublic/gbr-agent/internal/inject"

// newInjector returns the build-tagged platform injector from package inject.
func newInjector() inject.Injector {
	return inject.Default()
}
