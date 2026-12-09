package nexus

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestRequestLogsOmitURLUserInfo(t *testing.T) {
	const username = "nexus-user"
	const password = "nexus-secret"
	transportErr := errors.New("connection failed")
	for _, tc := range []struct {
		name string
		err  error
	}{
		{name: "success"},
		{name: "transport error", err: transportErr},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
			client := HTTPClient{
				Client: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					user, pass, ok := r.BasicAuth()
					if !ok || user != username || pass != password {
						t.Error("request lost its Basic Auth credentials")
					}
					if tc.err != nil {
						return nil, tc.err
					}
					return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Body: io.NopCloser(strings.NewReader(""))}, nil
				})},
				logger: logger,
			}
			req, err := http.NewRequest(http.MethodGet, "http://"+username+":"+password+"@nexus.example/repository/rocks/demo.rockspec", nil)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := client.doRequest(context.Background(), req)
			if resp != nil {
				resp.Body.Close()
			}
			if !errors.Is(err, tc.err) {
				t.Fatalf("doRequest() error = %v, want %v", err, tc.err)
			}
			if err != nil && (strings.Contains(err.Error(), username) || strings.Contains(err.Error(), password)) {
				t.Error("request error contains URL user information")
			}
			if output := logs.String(); strings.Contains(output, username) || strings.Contains(output, password) {
				t.Error("request log contains URL user information")
			} else if !strings.Contains(output, "http://nexus.example/repository/rocks/demo.rockspec") {
				t.Errorf("request log is missing the sanitized URL: %s", output)
			}
		})
	}
}
