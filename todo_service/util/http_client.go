package util

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/go-querystring/query"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

var (
	ErrCreatingRequest     = errors.New("error creating request")
	ErrSedingRequest       = errors.New("error sending request")
	ErrReadingBody         = errors.New("error reading body")
	ErrBuildingQueryParams = errors.New("error building query params")
	ErrResponse            = errors.New("error response")
)

type HTTPClient struct {
	client  *http.Client
	baseURL string
	headers map[string]string
}

type HTTPClientOption func(*HTTPClient)

func NewHTTPClient(options ...HTTPClientOption) *HTTPClient {
	client := &HTTPClient{
		client: &http.Client{
			Timeout:   0,
			Transport: otelhttp.NewTransport(http.DefaultTransport),
		},
		headers: make(map[string]string),
	}

	for _, option := range options {
		option(client)
	}

	return client
}

func WithTimeout(timeout time.Duration) HTTPClientOption {
	return func(c *HTTPClient) {
		c.client.Timeout = timeout
	}
}

func WithTransport(transport http.RoundTripper) HTTPClientOption {
	return func(c *HTTPClient) {
		c.client.Transport = otelhttp.NewTransport(transport)
	}
}

func WithBaseURL(baseURL string) HTTPClientOption {
	return func(c *HTTPClient) {
		c.baseURL = baseURL
	}
}

func WithHeader(header, value string) HTTPClientOption {
	return func(c *HTTPClient) {
		c.headers[header] = value
	}
}

func (hc *HTTPClient) Request(
	ctx context.Context,
	method, endpoint string,
	queryParams any,
	payload io.Reader,
) (*http.Response, []byte, error) {
	urlEndpoint := fmt.Sprintf("%s%s", hc.baseURL, endpoint)

	if queryParams != nil {
		qs, err := query.Values(queryParams)
		if err != nil {
			return nil, nil, ErrBuildingQueryParams
		}

		if encoded := qs.Encode(); encoded != "" {
			urlEndpoint = fmt.Sprintf("%s?%s", urlEndpoint, encoded)
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, urlEndpoint, payload)
	if err != nil {
		return nil, nil, ErrCreatingRequest
	}

	for header, value := range hc.headers {
		req.Header.Add(header, value)
	}

	fmt.Printf("TRANSPORT TYPE: %T\n", hc.client.Transport)
	resp, err := hc.client.Do(req)
	if err != nil {
		return nil, nil, ErrSedingRequest
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, ErrReadingBody
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp, body, fmt.Errorf("%w: %d", ErrResponse, resp.StatusCode)
	}

	return resp, body, nil
}
