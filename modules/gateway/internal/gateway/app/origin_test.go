package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnsafeRequestsRejectSiblingOrigins(t *testing.T) {
	req := httptest.NewRequest("POST", "https://editor.aura-platform.test/api/editor/v1/documents", http.NoBody)
	req.Header.Set("Origin", "https://shortlink.aura-platform.test")
	require.True(t, unsafeCrossOrigin(req))
	req.Header.Set("Origin", "https://editor.aura-platform.test")
	require.False(t, unsafeCrossOrigin(req))
	req.Header.Set("Sec-Fetch-Site", "same-site")
	require.True(t, unsafeCrossOrigin(req))
}
