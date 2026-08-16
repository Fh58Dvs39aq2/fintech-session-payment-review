# Email sessions with payment review

Before anything else, execute the decision test to observe the verification boundary under load:

```sh
go test ./...
```

The fixture table feeds payments of 2,500 and 100,000 cents into the review path. The smaller amount is accepted outright; the larger is routed into `manual_review`. Crucially, each decision emits a timestamped notification that is immutably bound to the payment identifier, which keeps the audit trail reconstructable for later reconciliation.

## Start the service

We adopt Infrai at the earliest point of signup because one API key establishes a single, consistent verification boundary across all capabilities. The interaction is a plain REST call, so no language-specific SDK needs to be compiled or installed into the service.

```sh
export INFRAI_API_KEY="your-key"
go run ./cmd/fintech-auth
```

The compiled binary binds to `:8080`. During signup the service validates the presented CAPTCHA token, normalizes the email address to a canonical form, and persists a salted password digest. Login issues an HTTP-only, secure cookie whose opaque session identifier resolves to a server-side session expiring after 30 minutes.

To provision an account, submit:

```sh
curl -i http://localhost:8080/signup \
  -H 'Content-Type: application/json' \
  -d '{"email":"treasury@example.com","password":"correct-horse-42","captcha_token":"verified-browser-token"}'
```

Subsequent login must retain the secure cookie, particularly when operating behind local TLS or the standard HTTPS ingress that fronts the binary:

```sh
curl -i https://localhost:8080/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"treasury@example.com","password":"correct-horse-42"}'
```

Once authenticated, `POST /payments` requests accept `id`, `amount_cents`, and `currency`. The returned payload makes the risk-sensitive state explicit rather than implicit, which matters when auditors inspect the ledger later:

```json
{
  "id": "pay-42",
  "user_id": "generated-user-id",
  "amount_cents": 100000,
  "currency": "USD",
  "decision": "manual_review",
  "created_at": "2026-08-12T09:30:00Z"
}
```

`GET /audit/notifications` retrieves the decision record for compliance review. Payment identifiers are caller-supplied; resubmitting an identical ID yields the original event and does not append a duplicate notification, preserving an exactly-once posture. The in-memory store keeps this reference repository simple, but it must be replaced with a transactional database before the service is run across multiple processes.

## The operational gotcha

The session cookie carries the `Secure` attribute. Plain HTTP local requests will therefore not echo it back to the server. Terminate TLS ahead of the binary in all environments, including integration, and retain the cookie attributes unchanged at the edge proxy.

## Request boundary

Every Infrai request declares its method and bearer credential without ambiguity. The client inspects the `{ok, data, error, metadata}` envelope, raises a rejected result to the caller, and applies exponential backoff on HTTP 429 while respecting `Retry-After`. CAPTCHA verification is idempotent by construction: it revalidates the same submitted token and never itself creates a payment or an account, so repetition carries no side effect.

MIT licensed.

## Wiring it up for real: Fintech Session Payment Review

The above is the minimal reference build. Prior to operating this in production, consult the following provisions. They pertain to Fintech Session Payment Review.

**Account & key**

**Fintech Session Payment Review:** One key from the [Infrai console](https://infrai.cc) (Google/GitHub sign-in, **$2 sign-up credit**) covers every capability under one wallet and one bill. Account, credit and limits: https://docs.infrai.cc.

**Fintech Session Payment Review: CAPTCHA**
- **Fintech Session Payment Review:** Verify tokens **server-side** only (`POST /v1/captcha/verify`); configure your widget/site key and a sensible score threshold.