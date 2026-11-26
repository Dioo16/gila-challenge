# MarketForge

Enterprise-style storefront for the e-commerce challenge: a Go API, a React storefront, MongoDB, product search and admin CRUD, a purchase flow, and a CSV load of the provided catalog.

Failures found in this tree are listed in [`BUGS.md`](BUGS.md), separate from the setup below.

## Requirements

To run and test the application, the host only needs Docker with Compose v2. Docker Desktop is enough on Windows and macOS. Go, Node, and Python are not required. The images install their own dependencies, and Compose loads the catalog.

Free ports **5173** (storefront), **8080** (API), and **27017** (MongoDB). The first build downloads the base images, the Go modules, and the npm packages.

## Run it with Docker

From the repository root:

```bash
docker compose up --build
```

Compose builds three services and runs a catalog import before the API starts:

| Service | Image work | What you open |
|---|---|---|
| `mongo` | `mongo:7`, data kept in the `mongodata` volume | `mongodb://localhost:27017` |
| `import` | `python:3.12-alpine` runs `scripts/import_csv.py` against the CSV, then exits | no port |
| `api` | `Dockerfile.api` runs `go mod download`, then builds the API | http://localhost:8080 |
| `web` | `Dockerfile.web` runs `npm install`, then `npm run build`, and serves the result with nginx | http://localhost:5173 |

`mongo` must pass its health check before the import runs. The API starts after that import exits successfully. The API container uses `APP_ENV=development.docker`, so it connects to `mongodb://mongo:27017` and the database `ecommerce`.

Compose reads `STRIPE_SECRET_KEY` from a `.env` file in the repository root and sets `PAYMENT_PROVIDER=stripe`. Copy `.env.example` to `.env` and put a Stripe test key there. `.env` is not committed. Without that key the stack still starts, and Checkout has no key to call Stripe.

When the stack is up:

- Storefront: http://localhost:5173
- API health: http://localhost:8080/healthz
- API readiness (checks MongoDB): http://localhost:8080/readyz

Stop it with Ctrl+C, or `docker compose down` from another shell. `docker compose down -v` also deletes the MongoDB volume.

## Scripts

### Load the example catalog

The example CSV was downloaded on **2026-11-26**.

Source: [Code Challenge E-Commerce](https://docs.google.com/spreadsheets/d/13kKAvnOmMk6SovPrvOTlvG0oTz6-gUn8BUsxSEoV-UA/edit?gid=262019509#gid=262019509)

Local copy: [`data/Code Challenge E-Commerce.csv`](data/Code%20Challenge%20E-Commerce.csv)

Compose runs this import when the `import` container is created. That path does not need Python on the host. The same script can be run again from the host, against the published MongoDB port, if Python 3 is installed:

```bash
./scripts/import_csv.sh
```

The same load without Bash:

```bash
python scripts/import_csv.py "data/Code Challenge E-Commerce.csv" --mongo-uri mongodb://localhost:27017 --database ecommerce
```

The script upserts by SKU and, when `data/product-image-urls.json` has an entry for that SKU, saves it as `image_url`. It prints `INSERT`, `UPDATE`, `REJECT`, or `SKIP` for each row. A second run updates products that are already there. Rows with a missing SKU, a bad price, or unsafe markup are rejected and stay out of the catalog.

This import is an operations script. The API does not expose a CSV upload route.

### Git hooks

```bash
./scripts/install_git_hooks.sh
```

That points Git at `backend/.githooks`.

- **pre-commit:** `gofmt`, the backend import check, `go vet` (or `golangci-lint` when it is installed), `go test ./internal/... ./cmd/api/route`, then the frontend `oxlint`, TypeScript check, and `npm test`.
- **pre-push:** `TEST_MONGO_URI` must be set. The hook then runs `go test ./... -count=1`, `go test -race ./...`, the frontend tests, and `npm run build`.

```bash
export TEST_MONGO_URI='mongodb://localhost:27017'
```

### Tests you can run yourself

These are optional. Testing the running application does not need them. They need Go 1.23 for the API and Node.js 22 for the storefront, plus MongoDB at `TEST_MONGO_URI` for the database suite. The Compose database on `mongodb://localhost:27017` is the one the hooks expect.

Backend unit tests, no database:

```bash
cd backend
go test ./internal/... ./cmd/api/route
```

Backend suite, including the MongoDB and feature tests:

```bash
cd backend
TEST_MONGO_URI='mongodb://localhost:27017' go test ./... -count=1
```

Statement coverage for the backend. `cmd/api/main.go` is left out of this count because it only starts the process and waits for a signal. A normal `go build` still compiles it.

```bash
cd backend
TEST_MONGO_URI='mongodb://localhost:27017' go test -tags coverage ./... -count=1 -coverpkg=./... -coverprofile=coverage.out -covermode=atomic
go tool cover -func=coverage.out
```

Frontend:

```bash
cd frontend
npm install
npm test
npm run lint
npm run typecheck
```

## Pay with the Stripe test card

Import the catalog first, then register or sign in at http://localhost:5173. Open a product, add it to the cart, and open the cart.

Fill the address (street, city, postal code, and country), choose 5 or 2 business days, and press **Pay with Stripe**. The browser leaves the store and opens Stripe Checkout.

On the Stripe page use the test card:

| Field | Value |
|---|---|
| Card number | `4242 4242 4242 4242` |
| Expiration | any future date, for example `12 / 34` |
| CVC | any 3 digits, for example `123` |
| Name | any name |
| Postal code, if Stripe asks | any 5 digits, for example `12345` |

Submit the payment. Stripe sends the browser back to the store. Stay on that page until it stops saying "Confirming your order…" and shows the order as **paid**. That page is what tells the API the Stripe session succeeded. Closing it early leaves the order pending.

No real charge is made. The key in `.env` has to be a Stripe test key.

## Open the admin

Creating an account in the store does not make that person an admin. The API reads the role from MongoDB when a user row exists for the Firebase user id. The id is on **Account**, in the **User ID** row.

1. Register and sign in.
2. Open http://localhost:5173/account and copy the User ID.
3. Insert that id into the Compose database. Replace both values with the account you just created:

```bash
docker compose exec mongo mongosh ecommerce --eval 'db.users.insertOne({_id: "PASTE_USER_ID", email: "you@example.com", name: "You", role: "admin", password_hash: "", created_at: new Date(), updated_at: new Date()})'
```

4. Sign out, then sign in again with the same email and password. Sign-in is what asks the API for the role.
5. The header shows **Admin**. The page is http://localhost:5173/admin/products.

The email in the insert has to be the same one used to register. Product create, edit, and delete on that page call the admin routes.

## What the project does

A shopper registers and signs in through Firebase. The storefront sends the Firebase ID token to the API. The API verifies that token. It does not create the account and it does not store the password. A normal registration is a customer. Admin product screens and the admin product routes require `role: "admin"` on the user stored in MongoDB. The steps are in [Open the admin](#open-the-admin).

The catalog supports text search, category, price, weight, minimum rating, stock, and paging. The header search shows product suggestions and keeps the filters already chosen on the catalog. Each product card, cart line, and product page shows the product photo, the description, the rating, and an add-to-cart control.

Checkout asks for a delivery address and a delivery speed:

- Standard, 5 business days: $4 plus $0.40 per kilogram.
- Express, 2 business days: $12 plus $1.20 per kilogram.
- Shipping tax is 8% of the shipping charge. Weekends are skipped when the arrival date is calculated.

The API reserves stock while the order is pending. The reservation lasts 30 minutes. A background worker releases expired reservations. With the Docker configuration the shopper is sent to Stripe Checkout. The success page confirms the payment with Stripe and marks the order paid. The cancel page releases the reservation. A paid order can be cancelled before its arrival date, refunded through Stripe, and rated once per product. Refund and cancel each ask for confirmation before the request is sent.

Customers see their orders on the buys page. Admins create, edit, and delete products at `/admin/products`.

## Approach

The API is a small set of layers with interfaces between them:

- `backend/cmd/api` starts the process and waits for a signal.
- `backend/cmd/api/route` is the HTTP map.
- `backend/internal/handler` reads the request and writes the response.
- `backend/internal/service` holds checkout, catalog, and auth rules.
- `backend/internal/repository` is the MongoDB access.
- `backend/internal/domain` holds products, orders, shipping, and validation.
- `backend/internal/payment` is the Stripe client and the fake provider.
- `backend/internal/worker` expires reservations and logs paid orders.
- `backend/internal/auth` verifies the Firebase ID token and the local login token.
- `backend/internal/middleware` applies the request id, CORS, and the role checks.
- `backend/internal/ports` is the interfaces those layers depend on.
- `backend/internal/environment` loads the YAML selected by `APP_ENV`.

The storefront is a React application. `frontend/src/main.tsx` starts it. `frontend/src/App.tsx` owns the routes and wraps them in the auth and cart providers. `Layout` is the header, the department bar, and the page frame. `ProtectedRoute` keeps the account, cart, checkout, orders, and admin screens behind a signed-in user, and the admin screen behind `role: admin`.

Pages, one screen each, live in `frontend/src/pages`: catalog, product, cart, checkout result, login, register, account, orders, and admin products. Shared pieces live in `frontend/src/components`: the product card, the product image, add to cart, and the rating. Shared types live in `frontend/src/types.ts`.

Each browser concern has its own folder under `frontend/src/services`:

- `api` calls the Go API.
- `auth` creates the Firebase account and reads the role from the API.
- `token` keeps the bearer token.
- `cart` keeps the cart in the browser and quotes shipping with the same rules as the API.

The production storefront is the nginx image. It serves the Vite build and proxies `/api/` and `/healthz` to the API.

Configuration is YAML in `backend/internal/environment/config`, selected with `APP_ENV`. Docker sets `APP_ENV=development.docker`. Empty environment variables do not override the YAML. `PAYMENT_PROVIDER`, `STRIPE_SECRET_KEY`, `STRIPE_WEBHOOK_SECRET`, `STRIPE_PUBLISHABLE_KEY`, and `FRONTEND_BASE_URL` do override it when they are non-empty. Compose uses that so the running container charges through Stripe while a test that loads the YAML without those variables still sees the `fake` provider.

Feature tests are Go (`backend/features`) and React (`frontend/src/bdd`). They describe the guest checkout, the pending-to-paid confirmation, catalog search, and the admin and account flows.

## Decisions and alternatives

**Go and React.** The challenge allows Java, Clojure, Python, PHP, or Go on the server, and JavaScript or ClojureScript on the client. Go keeps the API in one binary with a clear handler, service, and repository split. React 19 and Vite are the storefront. A single Java or Python service would also have met the brief. Two languages cost more to run locally, which is why Docker builds both.

**MongoDB.** The catalog is a document: product fields plus a list of reviews. MongoDB stores that shape directly and is the local database the challenge asks for. PostgreSQL with a reviews table was the other serious option. It would make reports easier and make the review list less natural to read and write.

**Firebase for accounts, the API for authorization.** The storefront creates the account. The API verifies the ID token and, when that user is not already in MongoDB, recognizes them from the token. The other option was a register endpoint that hashes passwords in this API. That would duplicate Firebase and would make the reviewer depend on a second account system. `POST /api/auth/login` remains for an email and password that already exist in MongoDB. There is no guest checkout and no guest button.

**Stripe in Docker, a fake provider in the default YAML.** A reviewer who puts a Stripe test key in `.env` is sent to Stripe Checkout, and the API checks that session before it marks the order paid. The other option was a fake "place order" button only. The fake provider is still in the code so tests and a run without `PAYMENT_PROVIDER=stripe` do not call Stripe. The test key stays in the local `.env` file. It is not committed, because GitHub rejects a push that contains it. The Docker YAML leaves `stripe_secret_key` empty, and Compose fills it from that file when the variable is set. Staging and production YAML files do not carry a key either.

**CSV as an operations script.** The provided sheet is a one-time catalog load: sanitize text, reject bad rows, upsert by SKU. The other option was an admin upload endpoint and a file picker. That belongs in the product once an admin is operating the store every day. For this challenge the script can be re-run against the Compose database and the rejection reasons stay in the terminal.

**Product photos as URLs in MongoDB.** Each product stores an `image_url`. The storefront shows that URL on the card, the cart, and the product page, and the browser loads the picture. A product with no URL still shows the category letter. Object storage such as S3 is the usual place for the file: the database would keep a URL you control. This stack has no object store and does not keep the image bytes in the repo. The URL points at a Wikimedia Commons file. `data/product-image-urls.json` is the list the import writes into MongoDB, including the license and the artist. `scripts/resolve_product_image_urls.py` refreshes that list. It does not download the files.

**Shipping inside the domain.** The two speeds, the weight rates, the 8% shipping tax, and the business-day calendar are fixed rules in `backend/internal/domain/shipping.go`. The same numbers are used when the cart shows the quote. A carrier rate API was the alternative. It needs a network, a key, and a failure path the review cannot control.

**Committed Firebase web config.** The browser must have the Firebase project settings to create the account. Those values are in `frontend/src/services/auth/firebase.ts`. Hiding them does not protect the project. Firebase security rules and the API token check do.

## API

| Method | Path | Who |
|---|---|---|
| `GET` | `/healthz`, `/readyz` | anyone |
| `GET` | `/api/products`, `/api/products/{id}`, `/api/products/categories` | anyone |
| `GET` | `/api/checkout/config` | anyone |
| `POST` | `/api/auth/login` | anyone, existing MongoDB user |
| `GET` | `/api/auth/me` | anyone with a bearer token |
| `POST` | `/api/checkout` | signed-in customer |
| `GET` | `/api/orders`, `/api/orders/{id}` | signed-in customer, own orders |
| `POST` | `/api/orders/{id}/confirm` | owner |
| `POST` | `/api/orders/{id}/cancel` | owner, before the arrival date |
| `POST` | `/api/orders/{id}/refund` | owner, paid Stripe order |
| `POST` | `/api/orders/{id}/rate` | owner, paid order |
| `POST`, `PUT`, `DELETE` | `/api/products` | admin |

## Configuration files

| File | Used for |
|---|---|
| `backend/internal/environment/config/development.yml` | API on the host |
| `backend/internal/environment/config/development.docker.yml` | API container |
| `backend/internal/environment/config/staging.yml` and `production.yml` | placeholders |
| `.env` | local `STRIPE_SECRET_KEY` for Compose, not committed |
| `.env.example` | the variable names, with an empty Stripe key |

`CONFIG_PATH` can point at another YAML file. `APP_ENV` selects the embedded file when `CONFIG_PATH` is empty.
