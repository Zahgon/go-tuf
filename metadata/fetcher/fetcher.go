// Copyright 2024 The Update Framework Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License
//
// SPDX-License-Identifier: Apache-2.0
//

package fetcher

import (
	"net/http"
	"time"

	"github.com/cenkalti/backoff/v5"
)

// httpClient interface allows us to either provide a live http.Client
// or a mock implementation for testing purposes
type httpClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// Fetcher interface
type Fetcher interface {
	// DownloadFile downloads a file from the provided URL, reading
	// up to maxLength of bytes before it aborts.
	// The timeout argument is deprecated and not used. To configure
	// the timeout (or retries), modify the fetcher instead. For the
	// DefaultFetcher the underlying HTTP client can be substituted.
	DownloadFile(urlPath string, maxLength int64, _ time.Duration) ([]byte, error)
}

// DefaultFetcher implements Fetcher
type DefaultFetcher struct {
	//  httpClient configuration
	httpUserAgent string
	client        httpClient
	// retry logic configuration
	retryOptions []backoff.RetryOption
}

func (d *DefaultFetcher) SetHTTPUserAgent(httpUserAgent string) { _ = "STUB: not implemented"; return }

// DownloadFile downloads a file from urlPath, errors out if it failed,
// its length is larger than maxLength or the timeout is reached.
func (d *DefaultFetcher) DownloadFile(urlPath string, maxLength int64, _ time.Duration) ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Use in case of multiple sessions.

// For backwards compatibility, if the client is nil, use the default client.

// Execute the request.

// Handle HTTP status codes.

// Get content length from header (might not be accurate, -1 or not set).

// Error if the reported size is greater than what is expected.

// Although the size has been checked above, use a LimitReader in case
// the reported size is inaccurate, or size is -1 which indicates an
// unknown length. We read maxLength + 1 in order to check if the read data
// surpassed our set limit.

// Error if the reported size is greater than what is expected.

func NewDefaultFetcher() *DefaultFetcher { _ = "STUB: not implemented"; return nil }

// default to attempting the HTTP request once

// NewFetcherWithHTTPClient creates a new DefaultFetcher with a custom httpClient
func (f *DefaultFetcher) NewFetcherWithHTTPClient(hc httpClient) *DefaultFetcher {
	_ = "STUB: not implemented"
	return nil
}

// NewFetcherWithRoundTripper creates a new DefaultFetcher with a custom RoundTripper
// The function will create a default http.Client and replace the transport with the provided RoundTripper implementation
func (f *DefaultFetcher) NewFetcherWithRoundTripper(rt http.RoundTripper) *DefaultFetcher {
	_ = "STUB: not implemented"
	return nil
}

func (f *DefaultFetcher) SetHTTPClient(hc httpClient) { _ = "STUB: not implemented"; return }

func (f *DefaultFetcher) SetTransport(rt http.RoundTripper) error {
	_ = "STUB: not implemented"
	return nil
}

func (f *DefaultFetcher) SetRetry(retryInterval time.Duration, retryCount uint) {
	_ = "STUB: not implemented"
	return
}

func (f *DefaultFetcher) SetRetryOptions(retryOptions ...backoff.RetryOption) {
	_ = "STUB: not implemented"
	return
}
