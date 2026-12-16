# Protocol: parental

## gRPC (`openpak.parental.v1.Parental`, port 20171)

For network adapters. Every call presents an adapter key in `x-internal-key`; the key names
the namespace (`PARENTAL_ADAPTER_KEYS`, `switch=…`), and every device call is scoped to it.
`GetSupervision`, `GetProfile`, `PutDevice`, `GetDevice`, `FindDevice`, `ListDevices`,
`DeleteDevice`, `IngestUsage`, `ListUsage`, `PollEvents`, `SubscribeEvents`. The comments in
`proto/openpak/parental/v1/parental.proto` are the contract.

`GetProfile.openverse` is the effective OpenVerse access every consumer follows: `read_post` for an
account nobody supervises, otherwise the parent's `openverse` profile key (`off`, `read`,
`read_post`; `off` when never set). A consumer that cannot reach the core treats the account as
supervised with OpenVerse `off`.

## HTTP (port 20170)

For the website and app. Every route but `GET /healthz` needs the website's
`X-Internal-Key` **and** the user's account-core session as `Authorization: Bearer`, resolved
by the core's `GET /v1/whoami` (only `active` accounts). Routes are in design section 3; an id
the caller may not see is 404.

## Rules

- A member accepts an owner invite; a guardian accepts its own invite. Pending grants nothing.
- Active supervisors edit the profile and overrides; the member reads its own profile. A member cannot leave an active supervision. The owner leaving ends it, restrictions included.
- A paired device's identity never changes; every device write names the version it read.
- Every change writes its audit row and its `parental_changed` event in its own transaction. The audit trail names fields, never values.
- Never logged: tokens, PINs, pairing codes, documents, usage payloads.
- Device blobs (they hold console PINs) are sealed at rest with AES-256-GCM under `PARENTAL_BLOB_KEY`, required at start; blobs still in clear are sealed at each start (see [design.md](design.md) section 7). `PARENTAL_BLOB_INSECURE_PLAINTEXT=1` is for development only.
- `account_deleted` on the account core's stream purges the account's parental data.

Console protocols stay in the adapters (`nx-pctl` for the Switch); nothing console-shaped is interpreted here.

## Experimental Fluxer setting

An active supervisor can set the optional `fluxer` key of the member's
profile through the existing versioned profile route. Adapters read it in
`GetProfile.profile_json`. No additional adapter key or migration is needed.
Valid values are `off`, `chat` and `chat_voice`. A missing value means
off for a supervised member. Use a read-modify-write with the current
version to preserve unrelated limits and retry conflicts after reloading.

This field is independent of OpenVerse. The website enforces age and
communication restrictions before granting access. Chat includes private
messages and friend requests. The voice option also includes calls,
screen sharing and video. Deploy the validator before enabling the
supervisor form. A deployment without Fluxer integration may store this
field without granting any Fluxer access.
