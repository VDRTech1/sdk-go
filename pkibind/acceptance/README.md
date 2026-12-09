# vdr-pki acceptance kit

These checks reproduce the vdr-pki release 1 acceptance on your own hosts, with your own OpenSSL.

Run them only in an organisation where test CAs and test certificates are permitted. Each run makes a new test CA. Disable it after the run (`vdr pki disable-certificate-authority --id <ca>`).

## What you need

- OpenSSL 3.5 or later (ML-DSA). Set `OPENSSL` to its path.
- Go 1.27 or later, `curl`, `python3`, `bash`.
- The CLI: `go install vdrtech.ai/sdk-go/cmd/vdr@latest`. Set `VDR_CLI` to its path.
- An access key with the PKI level `manage` (Owner, Administrator, or a custom role with PKI: Manage). Put it in `DIR/key.env` (mode 600):

      VDR_ACCESS_KEY_ID=...
      VDR_SECRET_ACCESS_KEY=...

Keep `DIR` private (mode 700). Delete the access key after the run.

## The checks

| check | how to run | what it proves |
|---|---|---|
| End to end | `OPENSSL=... VDR_CLI=... E2E_DOMAIN=test.<your registered domain> E2E_OTHER=<another registered domain> ./e2e.sh DIR` | CA (dual/v1), ML-DSA and ECDSA issue, scope refusal, OpenSSL chain checks, OCSP over HTTP, AIA, renewal, revocation, CRL checks, scope change, disable, audit chain (offline check in Python). |
| EST | `./est.sh DIR <ca>` with `DIR/curl.cfg` (`user = "<username>:<password>"`) and `DIR/bad.cfg` (a wrong password) | cacerts, simpleenroll (ECDSA and ML-DSA), simplereenroll, refusals, EST over plain HTTP refused. Make the credential with `vdr pki create-est-enrollment-credential --id <ca> --purpose client`. |
| ACME | `EAB_KEY=<hmac_key> go run ./acmetest <directory> <kid> <name> <txt hook>` | Account with a binding key, http-01 refusal, scope refusal, dns-01 checked by your CA server, ML-DSA certificate, ARI window, revocation. The TXT hook is a program: `hook set NAME VALUE` and `hook delete NAME`, in a DNS zone that your CA server resolves. Make the key with `vdr pki create-acme-binding-key --id <ca>`. |
| SCEP | `SCEP_CHALLENGE=<challenge> go run ./sceptest <scep url>` | GetCACaps, GetCACert, PKCSReq with an RSA key, wrong challenge refused, RenewalReq, a stranger's renewal refused. The CA needs the profile dual/v2 or classical/v2 and the purpose client. |
| Binding | `go run ../cmd/vdr-pki-bind --token-file T --dir D --once` | Both chains in files. Serve them with `openssl s_server -cert pq.crt -key pq.key -cert_chain pq.crt -dcert classical.crt -dkey classical.key -dcert_chain classical.crt`, then connect with `openssl s_client` and with `-sigalgs ECDSA+SHA256`. |
| Audit export | `go run ./auditverify pki-audit.jsonl` | The hash chain of an exported log, with no key and no network. Export it from the console (PKI › Audit log › Download) or from the `line` field of `vdr pki list-pki-audit`. |

## The audit hash rule

For each record: `hash = SHA-256(previous hash bytes || the record line with "hash":"")`. The first record's previous hash is 64 zeros. `seq` grows by one.

## Keys, requests and self-signed certificates on your own machine

`vdr-pki-tool` (in `../cmd/vdr-pki-tool`) makes the key on your machine and never sends it:

    go install vdrtech.ai/sdk-go/pkibind/cmd/vdr-pki-tool@latest
    vdr-pki-tool csr --alg ML-DSA-65 --cn web.infototal.pt --dns web.infototal.pt --out web
    vdr-pki-tool self-signed --alg ECDSA-P256 --cn lab.infototal.pt --dns lab.infototal.pt --days 365 --out lab
    vdr-pki-tool self-signed --alg ML-DSA-87 --cn "Lab Root" --ca --days 3650 --out labroot

Algorithms: ML-DSA-44, ML-DSA-65, ML-DSA-87, ECDSA-P256, ECDSA-P384, RSA-2048, RSA-3072, RSA-4096. It writes `<out>.key` (mode 600) and `<out>.csr` or `<out>.crt`, and it does not overwrite a file. Give a CSR to `vdr pki issue-pki-certificate`, the console's issue form, EST, or `certbot --csr` (ACME).
