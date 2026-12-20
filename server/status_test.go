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
	"bytes"
	"testing"

	"github.com/sandertv/gophertunnel/minecraft"
)

type pongRecorder struct {
	minecraft.NetworkListener
	data []byte
}

func (p *pongRecorder) PongData(data []byte) { p.data = data }

func TestPongAdvertisesLatestStableProtocol(t *testing.T) {
	recorder := &pongRecorder{}
	listener := statusNetworkListener{NetworkListener: recorder}
	source := []byte("MCPE;custom name;2225;1.26.60;3;20;17;Powered by TM-Dragonfly;Survival;1;19132;19132;0;0;")
	original := bytes.Clone(source)
	listener.PongData(source)
	want := "MCPE;custom name;2259;1.26.71;3;20;17;Powered by TM-Dragonfly;Survival;1;19132;19132;0;0;"
	if string(recorder.data) != want {
		t.Fatalf("pong = %q, want %q", recorder.data, want)
	}
	if !bytes.Equal(source, original) {
		t.Fatal("source pong was modified")
	}
	for _, data := range []string{"", "MCPE;short", "other;name;1;version;tail"} {
		listener.PongData([]byte(data))
		if string(recorder.data) != data {
			t.Fatalf("invalid pong changed to %q", recorder.data)
		}
	}
}

func TestAdvertisedProtocolMatchesLatestStable(t *testing.T) {
	found := false
	uc := DefaultConfig()
	for _, p := range uc.acceptedProtocols() {
		if p.ID() > advertisedProtocol.ID() {
			t.Fatalf("stable protocol %d is newer than advertised %d", p.ID(), advertisedProtocol.ID())
		}
		if p.ID() == advertisedProtocol.ID() {
			found = p.Ver() == advertisedProtocol.Ver()
		}
	}
	if !found {
		t.Fatal("advertised protocol is not enabled by default")
	}
}
