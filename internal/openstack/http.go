package openstack

import (
	"crypto/tls"
	"net/http"
	"time"
)

func newHttpClient(tlsConfig *tls.Config, timeout time.Duration) *http.Client {
	client := &http.Client{
		Timeout: timeout,
	}

	if tlsConfig != nil {
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.TLSClientConfig = tlsConfig
		client.Transport = transport
	}

	return client
}
