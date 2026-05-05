package requests

import (
	"net/http"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
)

// HTTPClient wraps an http.Client for making outbound requests.
type HTTPClient struct {
	client *http.Client
}

// BasicClient returns an HTTPClient with default settings.
func BasicClient() *HTTPClient {
	return &HTTPClient{client: &http.Client{}}
}

func (c *HTTPClient) send(request *http.Request) *Response {
	resp, err := c.client.Do(request)
	if err != nil {
		return &Response{RequestError: errors.RequestsError(err.Error())}
	}
	return &Response{body: resp.Body, Status: resp.StatusCode}
}

func (c *HTTPClient) sendRequest(method, url string, data interface{}, headers map[string]string) *Response {
	request, err := buildRequest(method, url, data, headers)
	if err != nil {
		return &Response{RequestError: errors.RequestsError(err.Error())}
	}
	return c.send(request)
}

// Get sends an HTTP GET request.
func (c *HTTPClient) Get(url string, headers map[string]string) *Response {
	return c.sendRequest("GET", url, nil, headers)
}

// Post sends an HTTP POST request.
func (c *HTTPClient) Post(url string, data interface{}, headers map[string]string) *Response {
	return c.sendRequest("POST", url, data, headers)
}

// Put sends an HTTP PUT request.
func (c *HTTPClient) Put(url string, data interface{}, headers map[string]string) *Response {
	return c.sendRequest("PUT", url, data, headers)
}

// Delete sends an HTTP DELETE request.
func (c *HTTPClient) Delete(url string, headers map[string]string) *Response {
	return c.sendRequest("DELETE", url, nil, headers)
}

// Options sends an HTTP OPTIONS request.
func (c *HTTPClient) Options(url string, headers map[string]string) *Response {
	return c.sendRequest("OPTIONS", url, nil, headers)
}
