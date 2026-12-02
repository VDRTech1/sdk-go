# API guide: requests and answers

All services follow the same conventions. Learn them once and every operation is predictable.

<a id="shape"></a>

## Requests

| Part | Convention |
|---|---|
| Base address | `https://api.vdrtech.ai/v1/<service>/…` |
| Methods | `GET` reads, `POST` creates or acts, `PATCH` changes, `DELETE` deletes. |
| Body | JSON, with `Content-Type: application/json`, at most 1 MB. Unknown fields are refused. |
| Path parameters | Where a path has `{id}`, give the resource ID, such as `vm-3f9a2c7d1e04`. |
| Query parameters | Filters on lists, such as `?subscription=7`. |

<a id="ids"></a>

## Resource IDs, subscriptions and regions

Where a path has `{id}`, give the resource ID, such as `vm-3f9a2c7d1e04`. The ID is in every answer and on the Resources page of the console.

A create without `subscription_id` puts the resource in the default subscription. Without `region`, it goes to your organisation's region.

Lists show the resources of every subscription the token can see. Add `subscription` to list one subscription only.

<a id="answers"></a>

## Answers

A list answers with all its items in one array, `items`. Filters, such as `subscription`, are query parameters.

Times are in UTC, in RFC 3339 form. A field that has no value is `null`.

A secret, such as a password or a secret access key, is in one answer only. Keep it when you get it.

| Status | Meaning |
|---|---|
| `200 OK` | A read or an action succeeded; the body is the result. |
| `201 Created` | The resource was created; the body is the new resource. |
| `202 Accepted` | The resource was created and its work continues. |
| `204 No Content` | Done; there is no body. |

<a id="async"></a>

## Long-running operations

Some operations go on after the answer, for example making a virtual machine. They answer 202; read the resource until its status is ready or running.

The command line waits for you with `--wait`, and the Go SDK has waiters such as `WaitInstance`.

<a id="versions"></a>

## Versions and changes

The version is the first part of every path, `/v1/`. Within a version we only add: new operations, new optional parameters and new fields in answers. Write your code so that it ignores fields it does not know.

A change that could break existing code gets a new version, and the old version keeps working while you move.

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-conventions/.
