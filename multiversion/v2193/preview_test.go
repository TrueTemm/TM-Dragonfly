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
