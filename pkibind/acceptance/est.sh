#!/bin/bash
# vdr-pki EST live test (VACP #23): the way a device enrols, with curl and OpenSSL 3.5+.
# DIR holds curl.cfg (user = "<username>:<password>" of a client credential, mode 600),
# bad.cfg (the same user with a wrong password) and key.env (a pki.admin access key).
#   ./deploy/pki-est-test.sh DIR <ca>
set -u
D=$1; CA=$2; cd "$D"; O=${OPENSSL:-/opt/homebrew/bin/openssl}; B=https://pki.vdrtech.ai/.well-known/est/$CA
ok(){ echo "PASS $*"; }; bad(){ echo "FAIL $*"; }
curl -s $B/cacerts | base64 -d > ca.p7 && n=$($O pkcs7 -inform DER -in ca.p7 -print_certs -noout | grep -c subject=) && ok "cacerts: $n certificates"; $O pkcs7 -inform DER -in ca.p7 -print_certs > cacerts.pem
$O ecparam -name prime256v1 -genkey -noout -out ec.key; $O req -new -key ec.key -subj /CN=laptop-7 -outform DER -out ec.der
$O genpkey -algorithm ML-DSA-65 -out pq.key 2>/dev/null; $O req -new -key pq.key -subj /CN=laptop-8 -outform DER -out pq.der
c=$(curl -s -o /dev/null -w "%{http_code}" -H "Content-Type: application/pkcs10" --data-binary "$(base64 < ec.der)" $B/simpleenroll); [ "$c" = 401 ] && ok "no credentials: 401" || bad "no creds $c"
c=$(curl -s -o /dev/null -w "%{http_code}" -K bad.cfg -H "Content-Type: application/pkcs10" --data-binary "$(base64 < ec.der)" $B/simpleenroll); [ "$c" = 401 ] && ok "wrong password: 401" || bad "wrong pw $c"
enrol(){ curl -s -w "\n%{http_code}" -K curl.cfg -H "Content-Type: application/pkcs10" --data-binary "$(base64 < $1)" $B/$2; }
for k in ec pq; do r=$(enrol $k.der simpleenroll); code=$(echo "$r" | tail -1); echo "$r" | sed '$d' | base64 -d > $k.p7 2>/dev/null
  if [ "$code" = 200 ]; then $O pkcs7 -inform DER -in $k.p7 -print_certs > $k.pem
    $O verify -purpose sslclient -CAfile cacerts.pem $k.pem >/dev/null 2>&1 && ok "simpleenroll $k verifies (sslclient)" || bad "verify $k"; else bad "enrol $k: $code"; fi; done
r=$(enrol ec.der simplereenroll); [ "$(echo "$r" | tail -1)" = 200 ] && ok "simplereenroll with the same names" || bad "reenroll"
$O req -new -key ec.key -subj /CN=other-host -outform DER -out other.der; r=$(enrol other.der simplereenroll); [ "$(echo "$r" | tail -1)" = 400 ] && ok "simplereenroll with other names refused" || bad "reenroll other"
c=$(curl -s -o /dev/null -w "%{http_code}" $B/csrattrs); [ "$c" = 204 ] && ok "csrattrs 204" || bad "csrattrs $c"
c=$(curl -s -o /dev/null -w "%{http_code}" http://pki.vdrtech.ai/.well-known/est/$CA/cacerts); [ "$c" = 403 ] && ok "EST over plain HTTP refused" || bad "http $c"
