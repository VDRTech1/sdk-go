# API guide: authentication and signing

Every call is made by a principal: an API token, which has roles like a person. The call proves which token it is with an access key signature, or with the token itself.

<a id="credentials"></a>

## Credentials

| Credential | How it is sent | Use it for |
|---|---|---|
| Access key (ID and secret) | A signature in the `Authorization` header; the secret is never sent | Everything that runs unattended: scripts, pipelines, tools. Recommended. |
| Bearer token | `Authorization: Bearer <token>` | Quick tests by hand. Whoever holds the token can use it until it expires. |

A token has at most two access keys. Its roles decide what its calls may do; a token without roles can only identify itself.

<a id="signing"></a>

## Request signing

Sign each request with the secret access key. The secret never leaves your computer, and a signed request cannot be changed or used again after five minutes.

```
Authorization: VDR1-HMAC-SHA256 Credential=<access key ID>/<yyyymmdd>, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature=<hex>
X-Vdr-Date: 20261127T101500Z
X-Vdr-Content-Sha256: <hex sha256 of the body>

canonical request = method \n path \n sorted query \n
                    host:<host>\nx-vdr-content-sha256:<hash>\nx-vdr-date:<date>\n \n
                    host;x-vdr-content-sha256;x-vdr-date \n body hash
string to sign    = "VDR1-HMAC-SHA256" \n date \n yyyymmdd/vdr_request \n hex(sha256(canonical request))
signing key       = HMAC(HMAC("VDR1" + secret, yyyymmdd), "vdr_request")
signature         = hex(HMAC(signing key, string to sign))
```

1. Take the time in UTC as `yyyymmddThhmmssZ` and put it in `X-Vdr-Date`.
2. Hash the body with SHA-256 (an empty body too) and put the hex value in `X-Vdr-Content-Sha256`.
3. Build the canonical request: the method, the path, the sorted query, the three signed headers, their names and the body hash, one per line.
4. Build the string to sign from the algorithm, the time, the scope and the hash of the canonical request.
5. Derive the signing key from the secret and the date, and sign the string with HMAC-SHA256.
6. Send the access key ID, the date, the signed header names and the signature in the `Authorization` header.

The server rebuilds the same text and compares signatures. A change to the method, the path, the query, the host, the body or the time makes the signature invalid.

<a id="python"></a>

## Example in Python

With an access key, in Python, with no library outside the standard one:

```
import datetime, hashlib, hmac, json, os, urllib.parse, urllib.request

KEY, SECRET = os.environ["VDR_ACCESS_KEY_ID"], os.environ["VDR_SECRET_ACCESS_KEY"]

def call(method, path, query=None, body=None):
    data = json.dumps(body).encode() if body is not None else b""
    date = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ")
    day, host = date[:8], "api.vdrtech.ai"
    q = sorted((urllib.parse.quote(k, safe="-_.~"), urllib.parse.quote(str(v), safe="-_.~")) for k, v in (query or {}).items())
    qs = "&".join(f"{k}={v}" for k, v in q)
    h = hashlib.sha256(data).hexdigest()
    canonical = "\n".join([method, urllib.parse.quote(path, safe="/-_.~"), qs,
        f"host:{host}\nx-vdr-content-sha256:{h}\nx-vdr-date:{date}\n",
        "host;x-vdr-content-sha256;x-vdr-date", h])
    sts = "\n".join(["VDR1-HMAC-SHA256", date, f"{day}/vdr_request", hashlib.sha256(canonical.encode()).hexdigest()])
    k = hmac.new(hmac.new(("VDR1" + SECRET).encode(), day.encode(), hashlib.sha256).digest(), b"vdr_request", hashlib.sha256).digest()
    sig = hmac.new(k, sts.encode(), hashlib.sha256).hexdigest()
    req = urllib.request.Request(f"https://{host}{path}" + (f"?{qs}" if qs else ""), data=data or None, method=method, headers={
        "Authorization": f"VDR1-HMAC-SHA256 Credential={KEY}/{day}, SignedHeaders=host;x-vdr-content-sha256;x-vdr-date, Signature={sig}",
        "X-Vdr-Date": date, "X-Vdr-Content-Sha256": h, "Content-Type": "application/json"})
    with urllib.request.urlopen(req) as r:
        return json.loads(r.read() or b"null")

print(call("GET", "/v1/compute/instances"))
```

<a id="rotation"></a>

## Rotating keys

1. Create the second access key on the token.
2. Move your scripts and tools to the new key.
3. Check the old key's last use on the API tokens page.
4. Delete the old key.

<a id="practice"></a>

## Security practice

- Use access keys, not bearer tokens, for anything that runs unattended.
- Give each script or pipeline its own API token with the smallest role it needs, on one subscription when possible.
- Keep secret access keys in a secrets manager or in environment variables, never in source code.
- Rotate keys regularly with the second key slot, and delete keys that are no longer used.
- Keep the computer's clock correct: a signed request is refused when its time differs from the server's by more than five minutes.

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-authentication/.
