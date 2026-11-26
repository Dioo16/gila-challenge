package features_test

import (
	"net/http"
	"testing"

	"github.com/cucumber/godog"
)

func (a *apiWorld) theClientCallsHealthz() error {
	return a.do(http.MethodGet, "/healthz", nil, false)
}

func (a *apiWorld) theClientCallsReadyz() error {
	return a.do(http.MethodGet, "/readyz", nil, false)
}

func TestHealthFeature(t *testing.T) {
	runFeature(t, "health.feature", func(ctx *godog.ScenarioContext, w *apiWorld) {
		ctx.Step(`^the client calls healthz$`, w.theClientCallsHealthz)
		ctx.Step(`^the client calls readyz$`, w.theClientCallsReadyz)
	})
}
