# API guide: quickstart

This guide takes you from nothing to a working API call. It takes about five minutes.

<a id="token"></a>

## Create a token and an access key

1. In the console, open Identity and access, API tokens.
2. Create a token. Give it a name that says what will use it, such as `ci-deploy`, and a lifetime.
3. Copy the access key ID and the secret access key. The secret is shown only once.
4. Open Roles and give the token a role. For this guide, `viewer` on your organisation is enough.

<a id="cli"></a>

## With the command line

Install the command line, save the key, and make a call:

```
go install vdrtech.ai/sdk-go/cmd/vdr@latest     # or download a release binary
vdr configure                                   # paste the access key ID and the secret
vdr iam get-caller-identity
vdr compute list-instances
```

The first call shows who the key is and its roles. The second lists your virtual machines.

<a id="go"></a>

## With the Go SDK

```
go get vdrtech.ai/sdk-go

package main

import (
	"context"
	"fmt"
	"log"

	vdr "vdrtech.ai/sdk-go"
)

func main() {
	c, err := vdr.New() // reads VDR_ACCESS_KEY_ID and VDR_SECRET_ACCESS_KEY, or ~/.vdr/credentials
	if err != nil {
		log.Fatal(err)
	}
	out, err := c.Compute.ListInstances(context.Background(), &vdr.ListInstancesInput{})
	if err != nil {
		log.Fatal(err)
	}
	for _, vm := range out.Items {
		fmt.Println(vm.ID, vm.Name, vm.Status)
	}
}
```

<a id="curl"></a>

## With curl

For a quick test you can send the token itself as a bearer token. Use access keys for anything that runs unattended.

```
curl -s https://api.vdrtech.ai/v1/iam/whoami -H "Authorization: Bearer $VDR_TOKEN"
```

<a id="next"></a>

## Next steps

- [Authentication and signing](api-authentication.md)
- [Requests and answers](api-conventions.md)
- [Errors, limits and retries](api-errors.md)
- [API operations reference](api-reference.md)

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-quickstart/.
