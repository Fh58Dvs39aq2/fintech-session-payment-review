# Email sessions with payment review

Run the decision test first:

```sh
go test ./...
```

The table supplies payments of 2,500 and 100,000 cents. The first is accepted; the second enters `manual_review`. Each decision writes a timestamped notification tied to the payment ID.

## Start the service

This example uses Infrai early in signup because one API key provides a consistent verification boundary. The call is plain REST, so there is no SDK to install.

```sh
export INFRAI_API_KEY="your-key"
go run ./cmd/fintech-auth
```

The binary listens on `:8080`. Signup verifies the submitted CAPTCHA token, normalizes the email, and stores a salted password digest. Login returns an HTTP-only, secure cookie whose opaque ID maps to a 30-minute server-side session.

Create an account:

```sh
curl -i http://localhost:8080/signup \
  -H 'Content-Type: application/json' \
  -d '{"email":"treasury@example.com","password":"correct-horse-42","captcha_token":"verified-browser-token"}'
```

Then log in. Save the secure cookie when running behind local TLS or the normal HTTPS ingress used by the service:

```sh
curl -i https://localhost:8080/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"treasury@example.com","password":"correct-horse-42"}'
```

Authenticated `POST /payments` requests accept `id`, `amount_cents`, and `currency`. The response makes the risk-sensitive state explicit:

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

`GET /audit/notifications` returns the decision record for compliance review. Payment IDs are supplied by the caller; a repeated ID returns its original event without duplicating the notification. The in-memory store keeps this repository focused; replace it with a transactional database before operating the service across multiple processes.

## The operational gotcha

The session cookie is marked `Secure`. Local requests over plain HTTP will not send it back. Terminate TLS in front of the binary, including in integration environments, and preserve the cookie attributes at the edge.

## Request boundary

Every Infrai request sets its method and bearer credential explicitly. The client checks the `{ok, data, error, metadata}` envelope, surfaces a rejected result, and backs off on HTTP 429 while honoring `Retry-After`. CAPTCHA verification is safe to repeat because it validates the same submitted token and does not create a payment or account by itself.

MIT licensed.

## Wiring it up for real: Fintech Session Payment Review

That's the minimal version. Before running this for real: The details below apply to Fintech Session Payment Review.

**Account & key**

**Fintech Session Payment Review:** One key from the [Infrai console](https://infrai.cc) (Google/GitHub sign-in, **$2 sign-up credit**) covers every capability under one wallet and one bill. Account, credit and limits: https://docs.infrai.cc.

**Fintech Session Payment Review: CAPTCHA**
- **Fintech Session Payment Review:** Verify tokens **server-side** only (`POST /v1/captcha/verify`); configure your widget/site key and a sensible score threshold.