# Users and streaming passwords

## Roles

| Role | Can |
|---|---|
| **Viewer** | watch live video and recordings |
| **Operator** | also manage channels, see and disconnect clients, delete recordings on the **Storage** page, and publish streams |
| **Admin** | everything, including users, the audit log and MediaMTX server settings |

## Invite someone

1. Go to **Users** and add a name and a role.
2. mtx-ui shows an invite link. Send it to the person.
3. They open it and choose their own password. The link works once, for 24 hours.

You never see or choose their password.

## Forgotten password

An admin can press **Reset password** next to a user on the **Users** page. This signs the user out everywhere
and gives you a new invite link for them.

If the only admin is locked out, run this on the server:

```sh
./mtx-ui users reset --data ./mtx-ui-data alice
```

It prints a new invite link for `alice`.

## Streaming passwords

Players such as VLC, and cameras that publish, sign in to MediaMTX directly, not through the browser. For them,
each user can create a **streaming password** on the **Account** page. Use it together with your user name:

```
rtsp://alice:STREAMING-PASSWORD@your-server:8554/cam/front
```

- Viewers can watch and play back with it. Operators and admins can also publish.
- It never gives access to the MediaMTX API or metrics.
- Creating a new one replaces the old one.
- It is shown only once, so copy it straight away.

::: warning
RTSP and RTMP send the streaming password unencrypted. If your cameras or players connect over a network you
do not trust, turn on RTSPS or RTMPS in MediaMTX.
:::
