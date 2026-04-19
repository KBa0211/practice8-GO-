package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGetRate(t *testing.T) {
	tests := []struct {
		name           string
		handler        http.HandlerFunc
		expectedRate   float64
		expectedErrMsg string
	}{
		{
			name: "Successful scenario",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{"base":"USD","target":"EUR","rate":0.85}`))
			},
			expectedRate:   0.85,
			expectedErrMsg: "",
		},
		{
			name: "API Business Error",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(`{"error": "invalid currency pair"}`))
			},
			expectedRate:   0,
			expectedErrMsg: "api error: invalid currency pair",
		},
		{
			name: "Malformed JSON",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(`{invalid_json`))
			},
			expectedRate:   0,
			expectedErrMsg: "decode error",
		},
		{
			name: "Slow Response/Timeout",
			handler: func(w http.ResponseWriter, r *http.Request) {
				time.Sleep(6 * time.Second)
			},
			expectedRate:   0,
			expectedErrMsg: "network error",
		},
		{
			name: "Server Panic / 500 Internal Server Error",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(`{}`))
			},
			expectedRate:   0,
			expectedErrMsg: "unexpected status: 500",
		},
		{
			name: "Empty Body",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte(``))
			},
			expectedRate:   0,
			expectedErrMsg: "decode error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(tt.handler)
			defer server.Close()

			service := NewExchangeService(server.URL)
			rate, err := service.GetRate("USD", "EUR")

			assert.Equal(t, tt.expectedRate, rate)
			if tt.expectedErrMsg != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedErrMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
