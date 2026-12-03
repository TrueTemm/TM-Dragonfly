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

package v2193

import (
	"bytes"
	"testing"

	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestPreviewScoreRemoval(t *testing.T) {
	p := Preview2192{}
	source := &packet.SetScore{Entries: []protocol.ScoreboardEntry{{
		EntryID: 2, IdentityType: protocol.ScoreboardIdentityRemove, ObjectiveName: "score",
	}}}
	buf := new(bytes.Buffer)
	p.ConvertFromLatest(source, nil)[0].Marshal(p.NewWriter(buf, 0))
	want := []byte{1, 0, 6, 'r', 'e', 'm', 'o', 'v', 'e', 4, 1, 1, 5, 's', 'c', 'o', 'r', 'e'}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("score removal = %x, want %x", buf.Bytes(), want)
	}
	in := p.Packets(false)[packet.IDSetScore]()
	in.Marshal(p.NewReader(buf, 0, true))
	got := p.ConvertToLatest(in, nil)[0].(*packet.SetScore)
	if buf.Len() != 0 || len(got.Entries) != 1 || got.Entries[0] != source.Entries[0] {
		t.Fatalf("score removal decoded as %#v", got)
	}
}

func TestPreviewDiagnosticsEntityLocation(t *testing.T) {
	for _, p := range []interface{ Packets(bool) packet.Pool }{Preview2192{}, Protocol{}} {
		pk := p.Packets(true)[packet.IDServerBoundDiagnostics]().(*ServerBoundDiagnostics)
		if !pk.WithEntityLocation {
			t.Fatal("diagnostics pool omitted the required entity location")
		}
	}
	data := []byte{1, 'a', 1, 'b', 42, 0, 0, 0, 0, 0, 0, 0, 50, 0, 0, 0x80, 0x3f, 0, 0, 0, 0, 0, 0, 0, 0, 7, 'n', 'e', 't', 'h', 'e', 'r', 'x'}
	in := &EntityDiagnosticTimingInfo{withLocation: true}
	buf := bytes.NewBuffer(data)
	in.Marshal(protocol.NewReader(buf, 0, true))
	position, hasPosition := in.Position.Value()
	dimension, hasDimension := in.Dimension.Value()
	if buf.Len() != 0 || !hasPosition || position[0] != 1 || !hasDimension || dimension != "netherx" || in.DurationNanos != 42 {
		t.Fatalf("entity diagnostics decoded as %#v with %d bytes left", in, buf.Len())
	}
	out := new(bytes.Buffer)
	in.Marshal(protocol.NewWriter(out, 0))
	if !bytes.Equal(out.Bytes(), data) {
		t.Fatalf("entity diagnostics = %x, want %x", out.Bytes(), data)
	}
}
