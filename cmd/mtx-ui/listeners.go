package main

import (
	"context"
	"fmt"
	"net"
	"net/http"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/httpapi"
)

// bindListeners opens the main listener and the callback listener. The callback listener is always
// plain HTTP and serves only the MediaMTX callbacks.
func bindListeners(ctx context.Context, cfg settings, certs certFiles, api *httpapi.Server) ([]httpListener, error) {
	main, err := bindListener(ctx, cfg.listen, api, certs)
	if err != nil {
		return nil, err
	}
	callbacks, err := bindListener(ctx, cfg.callbackListen, api.CallbackHandler(), certFiles{})
	if err != nil {
		_ = main.ln.Close()
		return nil, err
	}
	return []httpListener{main, callbacks}, nil
}

// bindListener opens addr and pairs it with a server for handler.
func bindListener(ctx context.Context, addr string, handler http.Handler, certs certFiles) (httpListener, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return httpListener{}, fmt.Errorf("listening on %s: %w", addr, err)
	}
	return httpListener{server: newHTTPServer(ctx, handler), ln: ln, certs: certs}, nil
}
