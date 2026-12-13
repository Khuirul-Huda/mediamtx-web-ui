// Package mtx is a client for the MediaMTX v1 control, playback, WebRTC and metrics servers.
package mtx

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	pageSize       = 1000
	maxJSONBody    = 8 << 20
	maxErrorBody   = 64 << 10
	maxMetricsBody = 4 << 20
)

// Endpoints are the base URLs of the MediaMTX servers, e.g. "http://127.0.0.1:9997".
type Endpoints struct{ API, Playback, WebRTC, Metrics string }

// Credentials are sent as HTTP Basic auth on every request when User is set.
type Credentials struct{ User, Pass string }

// Client talks to one MediaMTX instance.
type Client struct {
	endpoints   Endpoints
	credentials Credentials
	httpClient  *http.Client
}

// New returns a Client for the given endpoints. A nil httpClient uses http.DefaultClient.
func New(endpoints Endpoints, credentials Credentials, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{endpoints: endpoints.trimmed(), credentials: credentials, httpClient: httpClient}
}

// trimmed removes trailing slashes so that endpoint paths join cleanly.
func (e Endpoints) trimmed() Endpoints {
	return Endpoints{
		API:      strings.TrimRight(e.API, "/"),
		Playback: strings.TrimRight(e.Playback, "/"),
		WebRTC:   strings.TrimRight(e.WebRTC, "/"),
		Metrics:  strings.TrimRight(e.Metrics, "/"),
	}
}

// request describes one HTTP call. target is the full URL.
type request struct {
	method string
	target string
	body   io.Reader
	header http.Header
}

// send performs r with Basic auth when credentials are configured. The caller closes the response body.
func (c *Client) send(ctx context.Context, r request) (*http.Response, error) {
	httpReq, err := http.NewRequestWithContext(ctx, r.method, r.target, r.body)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}
	for key, values := range r.header {
		httpReq.Header[key] = values
	}
	if c.credentials.User != "" {
		httpReq.SetBasicAuth(c.credentials.User, c.credentials.Pass)
	}
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}
	return resp, nil
}

// call performs r, requires a 2xx answer and decodes the JSON body into out when out is not nil.
func (c *Client) call(ctx context.Context, r request, out any) error {
	resp, err := c.send(ctx, r)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if !isSuccess(resp.StatusCode) {
		return statusError(resp)
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxJSONBody)).Decode(out); err != nil {
		return fmt.Errorf("decoding response: %w", err)
	}
	return nil
}

// get performs a GET of target and decodes the JSON answer into out.
func (c *Client) get(ctx context.Context, target string, out any) error {
	return c.call(ctx, request{method: http.MethodGet, target: target}, out)
}

// writeJSON sends body as a JSON request with the given method and discards the answer.
func (c *Client) writeJSON(ctx context.Context, method, target string, body json.RawMessage) error {
	header := make(http.Header)
	header.Set("Content-Type", "application/json")
	return c.call(ctx, request{method: method, target: target, body: bytes.NewReader(body), header: header}, nil)
}

// api returns the full URL of a control API path.
func (c *Client) api(path string) string {
	return c.endpoints.API + path
}

// listPage is one page of a MediaMTX list answer.
type listPage[T any] struct {
	PageCount int `json:"pageCount"`
	Items     []T `json:"items"`
}

// listAll fetches every page of a MediaMTX list endpoint.
func listAll[T any](ctx context.Context, c *Client, endpoint string) ([]T, error) {
	var all []T
	for number := 0; ; number++ {
		var page listPage[T]
		target := fmt.Sprintf("%s?page=%d&itemsPerPage=%d", endpoint, number, pageSize)
		if err := c.get(ctx, target, &page); err != nil {
			return nil, fmt.Errorf("listing %s: %w", endpoint, err)
		}
		all = append(all, page.Items...)
		if number+1 >= page.PageCount {
			return all, nil
		}
	}
}

// escapePath escapes each segment of a MediaMTX path name and keeps the slashes between them.
func escapePath(name string) string {
	segments := strings.Split(name, "/")
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	return strings.Join(segments, "/")
}

// isSuccess reports whether an HTTP status code is 2xx.
func isSuccess(status int) bool {
	return status >= 200 && status < 300
}

// secondsToDuration converts MediaMTX's floating-point seconds into a time.Duration.
func secondsToDuration(seconds float64) time.Duration {
	return time.Duration(seconds * float64(time.Second))
}

// Info describes the running MediaMTX instance.
type Info struct {
	Version string    `json:"version"`
	Started time.Time `json:"started"`
}

// Info returns the version and start time of the MediaMTX instance.
func (c *Client) Info(ctx context.Context) (Info, error) {
	var info Info
	if err := c.get(ctx, c.api("/v3/info"), &info); err != nil {
		return Info{}, fmt.Errorf("getting info: %w", err)
	}
	return info, nil
}

// Metrics returns the Prometheus text body of the metrics server.
func (c *Client) Metrics(ctx context.Context) ([]byte, error) {
	resp, err := c.send(ctx, request{method: http.MethodGet, target: c.endpoints.Metrics + "/metrics"})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if !isSuccess(resp.StatusCode) {
		return nil, statusError(resp)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxMetricsBody+1))
	if err != nil {
		return nil, fmt.Errorf("reading metrics: %w", err)
	}
	if len(body) > maxMetricsBody {
		return nil, fmt.Errorf("reading metrics: body exceeds %d bytes", maxMetricsBody)
	}
	return body, nil
}
