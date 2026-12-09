#!/bin/bash
# vdr-pki end-to-end test against the live API (VACP #23). Run it with an
# admin access key of an organisation with a ready CA server. It makes a test CA in that organisation.
#   DIR/key.env: VDR_ACCESS_KEY_ID and VDR_SECRET_ACCESS_KEY of an admin access key (mode 600)
#   go install vdrtech.ai/sdk-go/cmd/vdr@latest; VDR_CLI=$(go env GOPATH)/bin/vdr
#   OPENSSL=/path/to/openssl VDR_CLI=... ./e2e.sh DIR
#   Then delete the access key.
# It makes a new test CA each run. Needs OpenSSL 3.5 or later (ML-DSA).
# E2E_DOMAIN: a name under a registered domain of the organisation (the CA's scope);
# E2E_OTHER: another registered domain (outside the CA's scope at first).
set -u
DOM=${E2E_DOMAIN:-e2e.pki.vdrtech.ai}; OTHER=${E2E_OTHER:-vdrtech.net}
D=$1; cd "$D"; set -a; . ./key.env; set +a
V=${VDR_CLI:-vdr}; O=${OPENSSL:-/opt/homebrew/bin/openssl}
ok(){ echo "PASS $*"; }; bad(){ echo "FAIL $*"; FAILS=$((${FAILS:-0}+1)); }
j(){ python3 -c "import json,sys; d=json.load(sys.stdin); print($1)"; }
t0=$(date +%s)
$V pki get-pki-server | j 'd["status"], d["version"]'
$V pki list-pki-profiles | j '[p["id"] for p in d["items"]]'
CA=$($V pki create-certificate-authority --cli-input-json '{"name":"VDR e2e test CA '"$(date +%H%M%S)"'","profile":"dual/v1","purposes":["server","client"],"scope":{"dns":["'$DOM'"],"ips":["10.200.0.0/24"]}}' > ca.json; j 'd["id"]' < ca.json)
[ -n "$CA" ] && ok "create CA $CA ($(j 'len(d["roots"]), "roots", len(d["intermediates"]), "intermediates"' < ca.json))" || { bad "create CA"; cat ca.json; exit 1; }
python3 - <<PY
import json; d=json.load(open("ca.json"))
for n in d["roots"]+d["intermediates"]:
    open(f'{n["chain"]}-{n.get("purpose") or "root"}.pem','w').write(n["pem"])
PY
$O genpkey -algorithm ML-DSA-65 -out pq.key 2>/dev/null; $O req -new -key pq.key -subj /CN=web.$DOM -addext "subjectAltName=DNS:web.$DOM,IP:10.200.0.7" -out pq.csr
$O ecparam -name prime256v1 -genkey -noout -out ec.key; $O req -new -key ec.key -subj /CN=web.$DOM -addext "subjectAltName=DNS:web.$DOM" -out ec.csr
$O req -new -key ec.key -subj /CN=evil.$OTHER -addext "subjectAltName=DNS:evil.$OTHER" -out out.csr
iss(){ python3 -c "import json,sys; print(json.dumps({'id':sys.argv[1],'csr':open(sys.argv[2]).read(),'purpose':sys.argv[3]}))" "$CA" "$1" "$2"; }
$V pki issue-pki-certificate --cli-input-json "$(iss pq.csr server)" > pq.json && ok "issue ML-DSA: $(j 'd["id"], d["chain"], d["algorithm"], d["not_after"][:10]' < pq.json)" || { bad "issue pq"; cat pq.json; }
$V pki issue-pki-certificate --cli-input-json "$(iss ec.csr server)" > ec.json && ok "issue ECDSA: $(j 'd["id"], d["chain"], d["algorithm"]' < ec.json)" || bad "issue ec"
if $V pki issue-pki-certificate --cli-input-json "$(iss out.csr server)" > out.json 2>&1; then bad "out-of-scope accepted"; else ok "out-of-scope refused: $(head -c 140 out.json)"; fi
for c in pq ec; do j 'd["chain_pem"]' < $c.json > $c-chain.pem; j 'd["cert_pem"]' < $c.json > $c-leaf.pem; done
$O verify -x509_strict -purpose sslserver -CAfile pq-root.pem -untrusted pq-server.pem pq-leaf.pem >/dev/null && ok "OpenSSL verifies the ML-DSA chain" || bad "verify pq"
$O verify -x509_strict -purpose sslserver -CAfile classical-root.pem -untrusted classical-server.pem ec-leaf.pem >/dev/null && ok "OpenSSL verifies the ECDSA chain" || bad "verify ec"
PQID=$(j 'd["id"]' < pq.json); ECID=$(j 'd["id"]' < ec.json)
ocspchk(){ # chain leaf want
  U=$($O x509 -in $2-leaf.pem -noout -ocsp_uri); R=$($O ocsp -issuer $1-server.pem -cert $2-leaf.pem -url "$U" -CAfile $1-root.pem -no_nonce -respout $2-ocsp.der 2>&1)
  echo "$R" | grep -q "Response verify OK" && echo "$R" | grep -q ": $3" && ok "OCSP $1 $3 ($(wc -c < $2-ocsp.der | tr -d ' ') B) via $U" || { bad "OCSP $1 $3"; echo "$R" | head -5; }
}
ocspchk pq pq good; ocspchk classical ec good
AIA=$($O x509 -in pq-leaf.pem -noout -ext authorityInfoAccess | grep -o 'http://[^ ]*\.crt'); curl -s -o aia.der "$AIA"
$O x509 -inform DER -in aia.der -noout -fingerprint -sha256 | cut -d= -f2 > a.fp; $O x509 -in pq-server.pem -noout -fingerprint -sha256 | cut -d= -f2 > b.fp
cmp -s a.fp b.fp && ok "AIA issuer download matches the intermediate ($AIA)" || bad "AIA"
$O genpkey -algorithm ML-DSA-65 -out pq2.key 2>/dev/null; $O req -new -key pq2.key -subj /CN=web.$DOM -addext "subjectAltName=DNS:web.$DOM,IP:10.200.0.7" -out pq2.csr
RJ=$(ID=$PQID python3 -c 'import json,os; print(json.dumps({"id":os.environ["ID"],"csr":open("pq2.csr").read(),"revoke_old":True}))')
$V pki renew-pki-certificate --cli-input-json "$RJ" > pq2.json && ok "renew: $(j 'd["id"], "replaces", d["replaces"]' < pq2.json)" || { bad renew; cat pq2.json; }
$V pki get-pki-certificate --id $PQID | j 'd["status"], d.get("reason")' | grep -q "revoked superseded" && ok "old certificate revoked (superseded)" || bad "old not revoked"
$V pki revoke-pki-certificate --id $ECID --reason keyCompromise | j 'd["status"], d["reason"]'
ocspchk classical ec revoked; cp pq-leaf.pem pqold-leaf.pem
URL=$($O x509 -in ec-leaf.pem -noout -ext crlDistributionPoints | grep -o 'http://[^ ]*'); echo "CRL $URL"
code=$(curl -s -o ec.crl -w "%{http_code} %{content_type}" "$URL"); echo "  $code, $(wc -c < ec.crl) bytes"
$O crl -inform DER -in ec.crl -CAfile classical-server.pem -noout -verify 2>&1 | grep -q "verify OK" && ok "CRL signature verifies" || bad "CRL verify"
$O crl -inform DER -in ec.crl -out ec-crl.pem; cat classical-server.pem classical-root.pem > cl-bundle.pem
$O verify -crl_check -CAfile cl-bundle.pem -CRLfile ec-crl.pem ec-leaf.pem 2>&1 | grep -q revoked && ok "revoked ECDSA leaf fails with CRL check" || bad "revocation not seen"
ocspchk pq pqold revoked
PURL=$($O x509 -in pq-leaf.pem -noout -ext crlDistributionPoints | grep -o 'http://[^ ]*'); curl -s -o pq.crl "$PURL"
$O crl -inform DER -in pq.crl -out pq-crl.pem; cat pq-server.pem pq-root.pem > pq-bundle.pem
$O verify -crl_check -CAfile pq-bundle.pem -CRLfile pq-crl.pem pq-leaf.pem 2>&1 | grep -q revoked && ok "superseded ML-DSA leaf fails with CRL check ($(wc -c < pq.crl) B CRL)" || bad "pq revocation"
j 'd["chain_pem"]' < pq2.json > pq2-chain.pem; j 'd["cert_pem"]' < pq2.json > pq2-leaf.pem
$O verify -crl_check -CAfile pq-bundle.pem -CRLfile pq-crl.pem pq2-leaf.pem >/dev/null 2>&1 && ok "renewed ML-DSA leaf passes with CRL check" || bad "renewed leaf"
if $V pki update-certificate-authority-scope --cli-input-json "{\"id\":\"$CA\",\"dns\":[\"$DOM\",\"example.com\"]}" >/dev/null 2>&1; then bad "scope with a domain that is not registered"; else ok "scope with a domain that is not registered refused"; fi
$V pki update-certificate-authority-scope --cli-input-json "{\"id\":\"$CA\",\"dns\":[\"$DOM\",\"$OTHER\"]}" > /dev/null && \
 $V pki issue-pki-certificate --cli-input-json "$(iss out.csr server)" > /dev/null && ok "scope change takes effect at once" || bad "scope"
$V pki disable-certificate-authority --id $CA > /dev/null; if $V pki issue-pki-certificate --cli-input-json "$(iss ec.csr server)" >/dev/null 2>&1; then bad "disabled CA issued"; else ok "disabled CA refuses"; fi
$V pki enable-certificate-authority --id $CA > /dev/null
$V pki list-pki-certificates --ca-id $CA | j 'len(d["items"]), "certificates:", sorted({i["status"] for i in d["items"]})'
$V pki list-pki-audit > audit.json; j '"audit", len(d["items"]), "records, chain_ok", d["chain_ok"]' < audit.json
python3 - <<'PY' && ok "offline audit check (independent hash code)" || bad "offline audit"
import json, hashlib
d = json.load(open("audit.json")); prev = bytes.fromhex(d["prev"])
for it in d["items"]:
    rec = json.loads(it["line"]); h = rec["hash"]
    line = it["line"].replace('"hash":"%s"' % h, '"hash":""')
    assert rec["prev"] == prev.hex(), "chain"
    assert hashlib.sha256(prev + line.encode()).hexdigest() == h, "hash %d" % rec["seq"]
    prev = bytes.fromhex(h)
print("  actions:", [json.loads(i["line"])["action"] for i in d["items"]][-9:])
PY
echo "time $(( $(date +%s) - t0 )) s, fails ${FAILS:-0}"
