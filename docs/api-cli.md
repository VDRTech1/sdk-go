# API guide: command line

The vdr command line gives every API operation as a command. It uses the same credentials as the SDK and prints JSON.

<a id="install"></a>

## Install

```
go install vdrtech.ai/sdk-go/cmd/vdr@latest
```

Or download a binary for Linux, macOS or Windows from the releases of the SDK, and check it against the SHA256SUMS file.

<a id="configure"></a>

## Configure

```
vdr configure                    # the default profile
VDR_PROFILE=staging vdr configure  # another profile
vdr --profile staging compute list-instances
```

The environment variables of the SDK also work: `VDR_ACCESS_KEY_ID`, `VDR_SECRET_ACCESS_KEY`, `VDR_TOKEN`, `VDR_PROFILE` and `VDR_ENDPOINT`.

<a id="commands"></a>

## Commands

A command is `vdr <service> <operation>`, with the operation written in lower case with hyphens. Each parameter is a flag with the same name.

```
vdr compute help                                   # the commands of a service
vdr compute create-instance --help                 # the parameters of a command
vdr compute create-instance --name web-1 --type micro --ssh-key "$(cat ~/.ssh/id_ed25519.pub)" --wait
vdr resources tag-resource --id vm-3f9a2c7d1e04 --tags '{"env":"prod"}'
vdr databases create-database --cli-input-json '{"server_id":"dbs-91c0a2e4b7d1","name":"shop"}'
```

- `--wait` waits until a created or changed virtual machine reaches its state.
- `--cli-input-json` gives all the parameters as one JSON object.
- Objects and lists as parameters are given as JSON.

<a id="scripting"></a>

## Scripting

The output is JSON, so it works with any JSON tool. Errors go to standard error, and the exit status is not zero.

```
vdr compute list-instances | jq -r '.items[] | select(.status=="running") | .id'
for id in $(vdr compute list-instances | jq -r '.items[].id'); do
  vdr resources tag-resource --id "$id" --tags '{"team":"web"}'
done
```

---

Generated from the API model of the VDR Tech platform. The same pages are at https://vdrtech.ai/docs/api-cli/.
