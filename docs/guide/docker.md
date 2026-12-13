# Docker

mtx-ui is also published as a container image, for `linux/amd64` and `linux/arm64`:

```
ghcr.io/khuirul-huda/mediamtx-web-ui
```

The image holds only the `mtx-ui` program. It does not contain MediaMTX: you run MediaMTX yourself, as
in [Getting started](./getting-started), or use the bundle below.

## Primary setup: next to MediaMTX on this machine

Use this when MediaMTX already runs on the same Linux machine. The container shares the machine's network,
so mtx-ui reaches MediaMTX on `127.0.0.1` exactly as a local install does. Add the settings from
[Connect MediaMTX](./connect-mediamtx) to `mediamtx.yml` first.

Save this as `deploy/compose.yaml`, or copy it from the repository:

```yaml
name: mtx-ui

services:
  mtx-ui:
    image: ghcr.io/khuirul-huda/mediamtx-web-ui:latest
    restart: unless-stopped
    network_mode: host
    read_only: true
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    environment:
      MTXUI_MTX_USER: mtx-ui
      MTXUI_MTX_PASS: ${MTXUI_MTX_PASS:?set MTXUI_MTX_PASS to the MediaMTX service password}
    volumes:
      - mtx-ui-data:/data

volumes:
  mtx-ui-data:
```

Start it with the service password in the environment:

```sh
MTXUI_MTX_PASS='pick-a-long-random-password' docker compose up -d
```

The password is the same one you put in `mediamtx.yml` for the service login. The settings mean:
`network_mode: host` shares the machine's network, `read_only` and `cap_drop` keep the container locked down,
and the data volume is the only place it writes.

## First run

Read the setup link from the log:

```sh
docker compose logs mtx-ui
```

Look for the line `First run: open http://127.0.0.1:8080/#/setup?token=...`. Open it in a browser on this
machine and create the admin account.

## Data and the secret key

Everything mtx-ui keeps is in the `mtx-ui-data` volume: the database, the sign-in data and the secret key
(`secret.key`). Back up the volume like any other database, and keep the backup private, because it contains
the key that opens the sealed camera addresses.

```sh
docker run --rm -v mtx-ui_mtx-ui-data:/data:ro -v "$PWD":/backup alpine \
  tar czf /backup/mtx-ui-data.tar.gz -C /data .
```

The volume name starts with the project name, `mtx-ui_`. Check it with `docker volume ls`.

### Using a key file

To keep the key outside the volume, give it as a file. Create it on the host, then let the container's user
read it and nobody else:

```sh
openssl rand -base64 32 > mtx-ui-secret.key
sudo chown 65532:65532 mtx-ui-secret.key
sudo chmod 600 mtx-ui-secret.key
```

The container runs as user 65532. Docker keeps the owner and mode of a mounted file, so a file that only you
can read cannot be read by the container. mtx-ui refuses a key file that other users can read. Then add the secret to
`compose.yaml`:

```yaml
services:
  mtx-ui:
    environment:
      MTXUI_SECRET_KEY_FILE: /run/secrets/mtx_secret_key
    secrets: [mtx_secret_key]

secrets:
  mtx_secret_key:
    file: ./mtx-ui-secret.key
```

If you already have a key in `secret.key` in the volume, do not add a key file. mtx-ui refuses to start when the
key does not match the database. See [Encrypted secrets](./encryption) before you change the key.

## Upgrading

Pull the new image and start the container again. The data volume stays as it is:

```sh
docker compose pull
docker compose up -d
```

mtx-ui upgrades its database when it starts. Back up the volume first.

## Bundle: mtx-ui and MediaMTX together

Use this when MediaMTX is not on the machine, or on Docker Desktop, where host networking is not available.
The bundle starts MediaMTX 1.22.1 next to mtx-ui on a private network. Only the web UI on port 8080 (HTTPS)
and RTSP on port 8554 are published.

Download the two files from the repository into one folder:
[`compose.bundle.yaml`](https://github.com/Khuirul-Huda/mediamtx-web-ui/blob/v1.1/deploy/compose.bundle.yaml) and
[`mediamtx.yml`](https://github.com/Khuirul-Huda/mediamtx-web-ui/blob/v1.1/deploy/mediamtx.yml). The comments in
them say what each setting does.

Start it, then open `https://<this machine>:8080`:

```sh
MTXUI_MTX_PASS='pick-a-long-random-password' docker compose -f compose.bundle.yaml up -d
docker compose -f compose.bundle.yaml logs mtx-ui
```

The certificate is made by mtx-ui and is not known to your browser, so the first visit shows a warning. The log
prints the certificate's SHA-256 fingerprint (`self-signed certificate ready`). Compare it with the one in the
browser's warning before you continue. To use your own certificate, mount it into the container and set
`MTXUI_TLS_CERT` and `MTXUI_TLS_KEY` instead of `MTXUI_TLS_SELF_SIGNED`.

Cameras and other publishers send video to `rtsp://<this machine>:8554/<path>`. mtx-ui checks each publish, as it
does with a local MediaMTX. The callback port 9180 stays on the private network; it is not published.

## Limits

- Host networking (the primary setup) works only on Linux. On Docker Desktop for Mac or Windows, use the bundle.
- The primary setup needs MediaMTX on the same machine. With MediaMTX elsewhere, use the bundle or run mtx-ui
  without Docker: see [All options](./options) for `--mtx-api` and the other MediaMTX addresses.
- The bundle uses the fixed addresses `172.30.0.0/24`. Change them in both files if they clash with your network.
- The bundled MediaMTX image has no shell and no `curl`, so it has no Docker health check of its own. mtx-ui
  checks MediaMTX through its API. For the same reason [Monitoring](./monitoring) does not work with the bundle:
  its hooks run `curl` inside the MediaMTX container.
- Live viewing in the browser through the bundle is not tested yet. WebRTC sends the video over UDP straight from
  MediaMTX to the browser, so it likely needs MediaMTX's WebRTC UDP port published and `webrtcAdditionalHosts`
  set to this machine's address. Recordings play through mtx-ui and do not need this.
