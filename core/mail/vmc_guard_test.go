package mail

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// TestVerifyVMCURLRefusesLocalAddresses: a mail names the certificate URL, so
// the fetch must not reach loopback or the local network.
func TestVerifyVMCURLRefusesLocalAddresses(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Write([]byte("not a certificate"))
	}))
	t.Cleanup(srv.Close)

	if verifyVMCURL(context.Background(), "example.com", srv.URL+"/vmc.pem") {
		t.Fatal("verifyVMCURL accepted a loopback URL")
	}
	if verifyVMCURL(context.Background(), "example.com", "https://192.168.1.10/vmc.pem") {
		t.Fatal("verifyVMCURL accepted a private address")
	}
	if n := hits.Load(); n != 0 {
		t.Fatalf("the production transport reached the local server %d times", n)
	}

	// Control: with a transport that may reach loopback, the same server is hit.
	prev := vmcTransport
	vmcTransport = srv.Client().Transport
	t.Cleanup(func() { vmcTransport = prev })
	verifyVMCURL(context.Background(), "example.com", srv.URL+"/vmc.pem")
	if hits.Load() == 0 {
		t.Fatal("control: the swapped transport did not reach the test server")
	}
}
