# Known failures

These are defects in the current tree. The README describes how the system is meant to run. This file is the list of places where that run fails.

## An account created in the app cannot administer products

Registration calls Firebase `createUserWithEmailAndPassword` and never sets a custom claim. On `GET /api/auth/me`, `parseFirebase` in `backend/internal/auth/firebase.go` treats the caller as a customer unless the ID token itself contains `role=admin`. The storefront then hides `/admin/products`, and `ProtectedRoute` sends a customer back to the catalog. The API does the same: `POST`, `PUT`, and `DELETE /api/products` sit behind `RequireAdmin`.

A reviewer who only uses the storefront can search and buy. They cannot create, edit, or delete a product. Nothing in this repository grants the admin claim.

## A successful Stripe payment can still expire

Docker sets `PAYMENT_PROVIDER=stripe`. Checkout creates a pending order, reserves the stock, and sends the browser to Stripe. The order becomes paid only when `CheckoutSuccessPage` calls `POST /api/orders/{id}/confirm`.

There is no Stripe webhook route. `stripe_webhook_secret` is loaded from YAML and never used. If the shopper pays and the success page does not run (closed tab, blocked navigation, confirm request fails), the order stays `pending`. `ExpiryWorker` selects pending orders whose `expires_at` has passed and releases them, which returns the stock. Stripe still holds the charge. The reservation window is 30 minutes.

## Stock reservation is not one database transaction

`CreatePendingWithReservation` decrements each product, then inserts the order. The rollback runs only when a later call in that same process returns an error. If the API process stops after a decrement and before the insert, the stock stays down and there is no order for the expiry worker to release.

The same gap exists on refund, cancel, and release: stock is restored first, and the order status is updated second. A crash between those writes leaves the stock restored while the order still says paid or pending.

## The storefront container does not proxy readiness

`frontend/nginx.conf` proxies `/api/` and `/healthz` to the API. It does not proxy `/readyz`. A request to http://localhost:5173/readyz is served as the React app. Readiness still works on http://localhost:8080/readyz.

## The CSV import does not apply the API product rules

`scripts/import_csv.py` rejects unsafe HTML in the name and the description. It does not reject an unsafe SKU. `domain.SanitizeProduct`, which `POST /api/products` uses, rejects that SKU. A row the admin API would refuse can still land in `products` when the script runs.

The script also writes the product with its own field mapping. It does not call the Go service, so later changes to product validation will not apply to the next import unless the script is changed too.
