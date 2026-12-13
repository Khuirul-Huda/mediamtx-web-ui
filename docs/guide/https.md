# HTTPS

Use HTTPS whenever mtx-ui is reached from another device. Without it, your session and your video travel over
the network unencrypted. Your password stays safe either way, because it is never sent.

mtx-ui will not start on a network address without HTTPS unless you pass `--insecure-plain-http`.

## Option 1: a certificate you already have

```sh
./mtx-ui --listen :443 --tls-cert /etc/ssl/mtx.crt --tls-key /etc/ssl/mtx.key
```

Certificates from Let's Encrypt or your company's CA work as they are.

## Option 2: let mtx-ui make one

```sh
./mtx-ui --listen :8443 --tls-self-signed
```

mtx-ui creates a certificate in `<data>/tls/` and reuses it on the next start. It makes a new one when the old one is
about to expire, or when you change the listen address. On start it logs the certificate's SHA-256 fingerprint.

Browsers do not know this certificate, so the first visit shows a warning. Compare the fingerprint in the warning
with the one in the log before you continue. You can also import `self-signed.crt` on your devices.

## Option 3: behind a reverse proxy

If nginx, Caddy or Traefik already handles HTTPS, keep mtx-ui on loopback and tell it which proxy to trust:

```sh
./mtx-ui --listen 127.0.0.1:8080 --trusted-proxy 127.0.0.1/32
```

Without `--trusted-proxy`, mtx-ui ignores `X-Forwarded-For`. Every visitor would then look like the proxy, and
they would all share one sign-in rate limit.

## What you get

- **TLS 1.3 only.** Older versions are refused.
- **Hybrid post-quantum key exchange.** X25519MLKEM768 is used whenever the browser supports it, which current
  Chrome, Edge and Firefox do. Otherwise mtx-ui falls back to X25519.
- **HSTS.** Browsers remember to use HTTPS for this site.
