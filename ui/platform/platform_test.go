package platform

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFromRequest(t *testing.T) {
	tests := []struct {
		_name   string
		headers map[string]string
		out     Platform
	}{
		{_name: "client hint macOS", headers: map[string]string{"Sec-CH-UA-Platform": `"macOS"`}, out: Mac},
		{_name: "client hint iOS", headers: map[string]string{"Sec-CH-UA-Platform": `"iOS"`}, out: Mac},
		{_name: "client hint Windows wins over a Mac user agent", headers: map[string]string{"Sec-CH-UA-Platform": `"Windows"`, "User-Agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)"}, out: Other},
		{_name: "Safari on a Mac", headers: map[string]string{"User-Agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15"}, out: Mac},
		{_name: "Firefox on a Mac", headers: map[string]string{"User-Agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 14.0; rv:130.0) Gecko/20100101 Firefox/130.0"}, out: Mac},
		{_name: "iPhone", headers: map[string]string{"User-Agent": "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)"}, out: Mac},
		{_name: "Windows", headers: map[string]string{"User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64)"}, out: Other},
		{_name: "Linux", headers: map[string]string{"User-Agent": "Mozilla/5.0 (X11; Linux x86_64)"}, out: Other},
		{_name: "no headers", out: Other},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			req := httptest.NewRequest("GET", "/", nil)
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}
			a.Equal(tt.out, FromRequest(req))
		})
	}
}

func TestContext(t *testing.T) {
	tests := []struct {
		_name string
		in    context.Context
		out   Platform
	}{
		{_name: "set", in: WithContext(context.Background(), Mac), out: Mac},
		{_name: "unset reads as other", in: context.Background(), out: Other},
	}

	for _, tt := range tests {
		t.Run(tt._name, func(t *testing.T) {
			a := assert.New(t)
			a.Equal(tt.out, FromContext(tt.in))
		})
	}
}
