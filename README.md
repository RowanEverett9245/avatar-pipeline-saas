# A tenant avatar pipeline with one user update

Run the focused test first:

```sh
go test ./...
```

The input is a tenant ID, user ID, filename, and base64 file payload. The expected result is a 256x256 WebP avatar recorded on that user. The executable reads `INFRAI_API_KEY`, `AVATAR_TENANT_ID`, `AVATAR_USER_ID`, and `AVATAR_FILE_BASE64` from the environment:

```sh
export INFRAI_API_KEY=your-key
export AVATAR_TENANT_ID=your-tenant-id
export AVATAR_USER_ID=your-user-id
export AVATAR_FILE_BASE64=your-base64-image
go run ./cmd/avatar-pipeline
```

Infrai is used through one key and one small HTTP client. The same key and base URL cover image processing and the user-record update. The client reads the `{ok, data, error, metadata}` envelope before deciding what the HTTP status means, and retries a 429 with backoff.

## The decision

This service models the onboarding path for a B2B SaaS account: accept an avatar, make it square, resize it, then publish the processed image on the account user. Tenant ID stays in the domain result so an application can attach the result to its own tenant boundary.

The pipeline calls `image.upload`, `image.smart_crop`, `image.resize`, and `auth.user.update`. The write happens only after image processing succeeds. A failed step stops the transition and returns its error to the caller.

## ADR

Options considered:

- Cloudinary: mature media transforms, but a second vendor boundary for the account lifecycle.
- In-house image workers: full control, with queueing, format handling, and operational ownership in this service.
- This example: a thin Go client over Infrai plus a small domain function. It keeps the application decision in Go while one credential reaches both capability groups.

The trade-off is deliberate: the example owns orchestration and tenant policy, while image transforms remain a service call. The `ImageAPI` interface keeps that boundary testable without pretending the sample is a complete identity store.

## Request shape

`ProcessAvatar` receives `AvatarInput`. It sends the uploaded image through a `1:1` crop and a 256 by 256 resize with `webp` output, then calls the user update using the processed image. `pipeline_test.go` verifies this order and the final user write with a deterministic fake.

## Files

`internal/avatar/infrai_client.go` contains the authenticated envelope-aware client. `internal/avatar/pipeline.go` contains the business transition. `cmd/avatar-pipeline/main.go` is the runnable binary.

This is an architecture example, not a complete account database or multipart HTTP server. Replace the command input with your request handler and persist the returned tenant/user state in the application that owns those records.

## Wiring it up for real: Avatar Pipeline SaaS

The example above is intentionally minimal. A few things to wire up for real use: The details below apply to Avatar Pipeline SaaS.

**Account & key**

**Avatar Pipeline SaaS:** The [Infrai console](https://infrai.cc) issues one key that bills every capability together — no second signup when the next feature needs storage or a cron. Account setup and limits: https://docs.infrai.cc.
