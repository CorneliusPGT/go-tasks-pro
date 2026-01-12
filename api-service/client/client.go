package client

import (
	"io"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	http    *http.Client
	baseURL string
}

func New(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		http: &http.Client{
			Timeout: 10 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:    10,
				IdleConnTimeout: 30 * time.Second,
			},
		},
	}
}

func (c *Client) request(method, path string, body io.Reader, query url.Values, headers http.Header) (*http.Response, error) {
	fullURL := c.baseURL + path

	if query != nil {
		fullURL += "?" + query.Encode()
	}

	req, err := http.NewRequest(method, fullURL, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if headers != nil {
		for k, v := range headers {
			req.Header[k] = v
		}
	}
	return c.http.Do(req)
}

func (c *Client) Post(path string, body io.Reader, headers http.Header) (*http.Response, error) {
	return c.request("POST", path, body, nil, headers)
}

func (c *Client) Get(path string, query url.Values, headers http.Header) (*http.Response, error) {
	return c.request("GET", path, nil, query, headers)
}

func (c *Client) Delete(path string, query url.Values, headers http.Header) (*http.Response, error) {
	return c.request("DELETE", path, nil, query, headers)
}
