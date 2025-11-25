package main_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	srv "l6-examples/http_test"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGreetingHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/greet?name=Alex", nil)
	w := httptest.NewRecorder()

	srv.GreetingHandler(w, req)

	assert.Equal(t, http.StatusOK, w.Code, "status code should be 200")
	var resp map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "Hello, Alex", resp["greeting"])
}
