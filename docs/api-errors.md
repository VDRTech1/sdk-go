# API guide: errors, limits and retries

Every error has the same shape, and every answer carries a request ID. This guide explains each status and what your code should do.

<a id="format"></a>

## Error format

An error answer has an HTTP status and a JSON body with a code and a message. Every answer carries `X-Vdr-Request-Id`; give it to support when you write.

```
{"error": {"code": "refused", "message": "Choose an instance type from ListInstanceTypes."}}
```

<a id="codes"></a>

## Status codes

| Status | Code | Meaning | What to do |
|---|---|---|---|
| 400 | `bad_request` | The request does not have the documented form. | Fix the request; do not retry it unchanged. |
| 401 | `unauthenticated` | No valid credential, or the key or token was revoked. | Check the key and the signature. |
| 401 | `request_expired` | The request time is more than five minutes from the server's. | Correct the computer's clock. |
| 403 | `forbidden` | The token's roles do not allow this. | Give the token a role on the right scope. |
| 404 | `not_found` | The resource does not exist, or the token cannot see it. | Check the ID and the token's subscription. |
| 409 | `not_enabled` | The service is not turned on for the organisation. | Turn the service on in the console. |
| 409 | `in_progress` | A request with the same idempotency key is still running. | Wait, then retry with the same key. |
| 413 | `too_large` | The body is larger than 1 MB. | Send a smaller body. |
| 422 | `refused` | The request is valid but cannot be done, for example a name already in use. | Read the message, change the request. |
| 429 | `throttled` | Too many calls. | Wait and retry with backoff. |
| 500 | `internal` | An error on our side. | Retry later; write to support with the request ID if it persists. |
| 503 | `unavailable` | A service did not answer. | Wait and retry with backoff. |

<a id="limits"></a>

## Rate limits

Each credential may make 20 calls a second, with short bursts up to 40. Wait and try again after a 429 or a 503; the SDK does this for you.

<a id="retries"></a>

## Retries and idempotency

Retry 429, 502, 503 and 504 with exponential backoff, for example after 0.5, 1 and 2 seconds. Do not retry other 4xx errors unchanged.

Send `X-Vdr-Idempotency-Key` with a POST to make it safe to send again. A second request with the same key gets the first answer, and nothing is done twice. The SDK does this for you.

| Situation | Answer |
|---|---|
| Same key, same request, first call finished | The first answer again, with `X-Vdr-Idempotent-Replay: true`. |
| Same key, first call still running | `409 in_progress`. |
| Same key, different request | `422 refused`. |
| First call failed with 429 or 5xx | The key is released; the retry runs normally. |

A key is kept for 24 hours, for each credential. Use a new random key, such as a UUID, for each new operation.

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-errors/.
