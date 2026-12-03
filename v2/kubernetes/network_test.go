package kubernetes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/anexia/go-anxsdk/internal"
	"github.com/stretchr/testify/require"
)

func TestUpdateErrorIncludesURLIdentifier(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "missing", http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)

	c := newNodepoolNetworksClient(internal.NewTransport(srv.URL, "token", srv.Client()), EnvProduction)
	_, err := c.Update(t.Context(), "223564d85cec4097a4daa4740375e5d5", NodepoolNetworkUpdateRequest{
		Name: "76925fee3034431db1af132daa154794",
	})
	require.ErrorContains(t, err, "223564d85cec4097a4daa4740375e5d5")
	require.ErrorContains(t, err, "76925fee3034431db1af132daa154794")
}
