/*
 _____               _____
|_   _| __ _   _  __|_   _|__ _ __ ___  _ __ ___
  | || '__| | | |/ _ \| |/ _ \ '_ ` _ \| '_ ` _ \
  | || |  | |_| |  __/| |  __/ | | | | | | | | | |
  |_||_|   \__,_|\___||_|\___|_| |_| |_|_| |_| |_|

 _____ __  __       ____                               __ _
|_   _|  \/  |     |  _ \ _ __ __ _  __ _  ___  _ __  / _| |_   _
  | | | |\/| |_____| | | | '__/ _` |/ _` |/ _ \| '_ \| |_| | | | |
  | | | |  | |_____| |_| | | | (_| | (_| | (_) | | | |  _| | |_| |
  |_| |_|  |_|     |____/|_|  \__,_|\__, |\___/|_| |_|_| |_|\__, |
                                    |___/                   |___/

@author TrueTemm
@link   https://github.com/TrueTemm
TM-Dragonfly Project
*/

package server

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/df-mc/go-nethernet"
	"github.com/df-mc/go-nethernet/endpoint"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestNetherNetSharedSignalingPort(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	certDER, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Now().Add(-time.Minute),
		NotAfter:     time.Now().Add(time.Hour),
		DNSNames:     []string{"localhost"},
	}, &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Now().Add(-time.Minute),
		NotAfter:     time.Now().Add(time.Hour),
		DNSNames:     []string{"localhost"},
	}, key.Public(), key)
	if err != nil {
		t.Fatal(err)
	}
	cert := tls.Certificate{Certificate: [][]byte{certDER}, PrivateKey: key}
	conn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/join" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
	})}
	defer server.Close()
	go server.Serve(mixedHTTPListener{Listener: conn, TLS: &tls.Config{Certificates: []tls.Certificate{cert}}})

	client := &http.Client{Timeout: 3 * time.Second}
	secureClient := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	for _, tc := range []struct {
		url    string
		client *http.Client
	}{
		{"http://" + conn.Addr().String() + "/v1/join", client},
		{"https://" + conn.Addr().String() + "/v1/join", secureClient},
	} {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, tc.url, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := tc.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: status %d", tc.url, resp.StatusCode)
		}
	}
}

func TestModernPreviewsSpawnOnNetherNet(t *testing.T) {
	uc := DefaultConfig()
	uc.Network.EnablePreviews = true
	cfg := uc.minecraftListenConfig(Config{
		Compression: packet.SnappyCompression, AuthDisabled: true, Allower: allower{},
	})
	for _, id := range []int32{2144, 2164, 2171, 2177, 2181, 2187, 2192, 2207, 2208, 2211, 2216, 2223, 2235, 2238, 2239, 2250, 2259, 2269, 2272} {
		t.Run(fmt.Sprint(id), func(t *testing.T) {
			index := slices.IndexFunc(cfg.AcceptedProtocols, func(p minecraft.Protocol) bool { return p.ID() == id })
			if index < 0 {
				t.Fatalf("protocol %d missing from listener", id)
			}
			p := cfg.AcceptedProtocols[index]
			handler := endpoint.NewHandler()
			signaling := httptest.NewServer(handler)
			defer signaling.Close()
			server := minecraft.NetherNet{
				Signaling: handler, ListenConfig: nethernet.ListenConfig{DisableTrickleICE: true, AllowAnonymous: true},
			}
			listener, err := cfg.ListenNetwork(server, handler.NetworkID())
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()

			done, release := make(chan error, 1), make(chan struct{})
			defer close(release)
			go func() {
				conn, err := listener.Accept()
				if err != nil {
					done <- err
					return
				}
				defer conn.Close()
				done <- conn.(*minecraft.Conn).StartGameTimeout(minecraft.GameData{
					WorldName: "Preview", EntityUniqueID: 1, EntityRuntimeID: 1,
				}, 5*time.Second)
				<-release
			}()

			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			dialer := minecraft.Dialer{Protocol: p, EnableLegacyAuth: true}
			client, err := dialer.DialContextNetwork(ctx, minecraft.NetherNet{
				Signaling: endpoint.NewClient(), Dialer: nethernet.Dialer{DisableTrickleICE: true},
			}, signaling.URL)
			if err != nil {
				t.Fatal(err)
			}
			defer client.Close()
			if err := client.DoSpawnContext(ctx); err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if got := client.GameData().BaseGameVersion; got != p.Ver() {
				t.Fatalf("base game version = %q, want %q", got, p.Ver())
			}
		})
	}
}

func TestPreviewProtocolsOptIn(t *testing.T) {
	uc := DefaultConfig()
	if uc.Network.EnablePreviews {
		t.Fatal("previews enabled by default")
	}
	ids := make(map[int32]bool)
	for _, p := range uc.acceptedProtocols() {
		if ids[p.ID()] {
			t.Fatalf("duplicate protocol %d", p.ID())
		}
		ids[p.ID()] = true
	}
	for _, id := range []int32{589, 630, 819, 860, 2168, 2169, 2193, 2225, 2259} {
		if !ids[id] {
			t.Errorf("stable protocol %d missing by default", id)
		}
	}
	previewIDs := []int32{598, 609, 785, 897, 998, 2138, 2144, 2164, 2171, 2177, 2181, 2187, 2192, 2207, 2208, 2211, 2216, 2223, 2235, 2238, 2239, 2250, 2269, 2272}
	for _, id := range previewIDs {
		if ids[id] {
			t.Errorf("preview protocol %d enabled by default", id)
		}
	}
	uc.Network.EnablePreviews = true
	for _, p := range uc.acceptedProtocols() {
		delete(ids, p.ID())
	}
	if len(ids) != 0 {
		t.Fatalf("enabling previews removed stable protocols: %v", ids)
	}
	for _, p := range uc.acceptedProtocols() {
		ids[p.ID()] = true
	}
	for _, id := range previewIDs {
		if !ids[id] {
			t.Errorf("preview protocol %d missing after opt-in", id)
		}
	}
}
