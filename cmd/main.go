// @title Arithmetic Progression API
// @version 1.0
// @description HTTP API for queueing and tracking arithmetic progression tasks
// @schemes http
// @BasePath /
package main

import (
	"ar-progression/internal/app"
	"github.com/spf13/pflag"
)

func main() {
	maxConcurrency := pflag.Int("max-concurrency", 0, "maximum number of tasks processed in parallel")
	pflag.Parse()

	app.New(*maxConcurrency).Run()
}
