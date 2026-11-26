package features_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/cucumber/godog"
	"github.com/dioeng/ecommerce-challenge/cmd/api/route"
	"github.com/dioeng/ecommerce-challenge/internal/auth"
	"github.com/dioeng/ecommerce-challenge/internal/handler"
	"github.com/dioeng/ecommerce-challenge/internal/payment"
	"github.com/dioeng/ecommerce-challenge/internal/repository"
	"github.com/dioeng/ecommerce-challenge/internal/service"
	"github.com/dioeng/ecommerce-challenge/internal/worker"
)

type apiWorld struct {
	handler   http.Handler
	tokens    *auth.TokenService
	users     *repository.UserRepo
	products  *repository.ProductRepo
	status    int
	body      map[string]any
	rawBody   []byte
	productID string
	orderID   string
	token     string
}

func (a *apiWorld) reset() {
	a.status = 0
	a.body = map[string]any{}
	a.rawBody = nil
}

func (a *apiWorld) theAPIIsAvailable() error {
	uri := os.Getenv("TEST_MONGO_URI")
	if uri == "" {
		return godog.ErrSkip
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	dbName := fmt.Sprintf("ecommerce_bdd_%d", time.Now().UnixNano())
	mongoDB, err := repository.Connect(ctx, uri, dbName)
	if err != nil {
		return err
	}

	a.tokens = auth.NewTokenService("bdd-secret-key-123456", time.Hour)
	a.products = repository.NewProductRepo(mongoDB.Database)
	orderRepo := repository.NewOrderRepo(mongoDB)
	a.users = repository.NewUserRepo(mongoDB.Database)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	authSvc := service.NewAuthService(a.users, a.tokens, log)
	productSvc := service.NewProductService(a.products, log)
	checkoutSvc := service.NewCheckoutService(
		a.products,
		orderRepo,
		payment.FakeProvider{FrontendBaseURL: "http://localhost"},
		worker.LogNotifier{Log: log},
		time.Minute,
		log,
	)

	a.handler = route.New(route.Dependencies{
		Log:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		Origin:   "http://localhost",
		Tokens:   a.tokens,
		Auth:     handler.NewAuthHandler(authSvc),
		Products: handler.NewProductHandler(productSvc),
		Checkout: handler.NewCheckoutHandler(checkoutSvc, "fake"),
		Health:   handler.NewHealthHandler(mongoDB.Client),
	})
	a.token = ""
	return nil
}

func (a *apiWorld) do(method, path string, body any, withAuth bool) error {
	a.reset()
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if withAuth && a.token != "" {
		req.Header.Set("Authorization", "Bearer "+a.token)
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	a.status = rec.Code
	a.rawBody = rec.Body.Bytes()
	_ = json.Unmarshal(a.rawBody, &a.body)
	return nil
}

func (a *apiWorld) theResponseStatusShouldBe(code int) error {
	if a.status != code {
		return fmt.Errorf("expected status %d got %d body=%s", code, a.status, string(a.rawBody))
	}
	return nil
}

func (a *apiWorld) theResponseShouldIncludeAToken() error {
	if token, _ := a.body["token"].(string); token == "" {
		return fmt.Errorf("token missing in response: %s", string(a.rawBody))
	}
	return nil
}

func initFeatureContext(ctx *godog.ScenarioContext, w *apiWorld) {
	ctx.Step(`^the API is available$`, w.theAPIIsAvailable)
	ctx.Step(`^the response status should be (\d+)$`, w.theResponseStatusShouldBe)
	ctx.Step(`^the response should include a token$`, w.theResponseShouldIncludeAToken)
}

func runFeature(t *testing.T, path string, init func(*godog.ScenarioContext, *apiWorld)) {
	t.Helper()
	suite := godog.TestSuite{
		ScenarioInitializer: func(ctx *godog.ScenarioContext) {
			w := &apiWorld{}
			initFeatureContext(ctx, w)
			init(ctx, w)
		},
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{path},
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatalf("feature failed: %s", path)
	}
}
