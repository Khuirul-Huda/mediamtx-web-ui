# Getting started

This takes about five minutes. You need a running [MediaMTX](https://mediamtx.org) server. mtx-ui is tested
with MediaMTX v1.22.1.

## 1. Download

Get the archive for your computer from the
[releases page](https://github.com/Khuirul-Huda/mediamtx-web-playlist/releases) and unpack it. Inside is a
single program, `mtx-ui` (`mtx-ui.exe` on Windows).

::: details Check the download (optional)
Each release lists a `checksums.sha256` file:

```sh
sha256sum -c checksums.sha256 --ignore-missing
```

With the GitHub CLI you can also check that the file was built by this repository's release workflow:

```sh
gh attestation verify mtx-ui_v1.1.0_linux_amd64.tar.gz --repo Khuirul-Huda/mediamtx-web-playlist
```
:::

## 2. Let MediaMTX talk to mtx-ui

Add a few lines to `mediamtx.yml` and restart MediaMTX. The
[Connect MediaMTX](./connect-mediamtx) page shows exactly which ones.

## 3. Start mtx-ui

Choose a login that mtx-ui will use when it talks to MediaMTX, then start it:

```sh
export MTXUI_MTX_USER=mtx-ui
export MTXUI_MTX_PASS='pick-a-long-random-password'
./mtx-ui
```

The first time, it prints a link like this:

```
First run: open http://127.0.0.1:8080/#/setup?token=... to create the admin account.
```

## 4. Create your admin account

Open the link in your browser, choose a name and a password, and you are in.

Next, [invite the other people](./users) who should see your cameras.

::: tip Using it from other devices
By default mtx-ui only listens on this computer (`127.0.0.1`). To open it from your phone or another PC, turn
on [HTTPS](./https) and listen on all addresses, for example `--listen :8443 --tls-self-signed`.
:::
