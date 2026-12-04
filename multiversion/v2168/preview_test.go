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

package v2168

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestPreview2138Transfer(t *testing.T) {
	p := Protocol{PreviewVersion: 2138}
	source := &packet.Transfer{Address: "example.org", Port: 19132}
	buf := new(bytes.Buffer)
	p.ConvertFromLatest(source, nil)[0].Marshal(p.NewWriter(buf, 0))
	want := []byte("\x0bexample.org\xbc\x4a\x00\x00")
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("transfer = %x, want %x", buf.Bytes(), want)
	}
	in := p.Packets(false)[packet.IDTransfer]()
	in.Marshal(p.NewReader(buf, 0, true))
	got := p.ConvertToLatest(in, nil)[0].(*packet.Transfer)
	if buf.Len() != 0 || got.Address != source.Address || got.Port != source.Port {
		t.Fatalf("transfer decoded as %#v with %d bytes left", got, buf.Len())
	}
}

func TestPreview2144GameRules(t *testing.T) {
	p := Protocol{PreviewVersion: 2144}
	fixture, err := hex.DecodeString("020f706c61796572576179706f696e74730102010000000a6c6f6361746f72626172010101")
	if err != nil {
		t.Fatal(err)
	}
	buf := bytes.NewBuffer(fixture)
	change := p.Packets(false)[packet.IDGameRulesChanged]().(*packet.GameRulesChanged)
	change.Marshal(p.NewReader(buf, 0, true))
	if buf.Len() != 0 || len(change.GameRules) != 2 || change.GameRules[0].Value != uint32(1) || change.GameRules[1].Value != true {
		t.Fatalf("game rules changed decoded as %#v with %d bytes left", change, buf.Len())
	}

	game := &packet.StartGame{GameRules: []protocol.GameRule{{Name: "spawnRadius", Value: uint32(10)}}}
	old, stable := new(bytes.Buffer), new(bytes.Buffer)
	p.ConvertFromLatest(game, nil)[0].Marshal(p.NewWriter(old, 0))
	release := Protocol{PreviewVersion: 2164}
	release.ConvertFromLatest(game, nil)[0].Marshal(release.NewWriter(stable, 0))
	if !bytes.Contains(old.Bytes(), []byte("spawnRadius\x00\x02\x0a")) ||
		!bytes.Contains(stable.Bytes(), []byte("spawnRadius\x00\x02\x0a\x00\x00\x00")) {
		t.Fatal("start game integer rule did not use the protocol-specific width")
	}
	in := p.Packets(false)[packet.IDStartGame]()
	in.Marshal(p.NewReader(old, 0, true))
	got := p.ConvertToLatest(in, nil)[0].(*packet.StartGame)
	if old.Len() != 0 || len(got.GameRules) != 1 || got.GameRules[0].Value != uint32(10) {
		t.Fatalf("start game rules decoded as %#v with %d bytes left", got.GameRules, old.Len())
	}
}

func TestPreview2144LimitedChunk(t *testing.T) {
	p := Protocol{PreviewVersion: 2144}
	source := &packet.LevelChunk{Position: protocol.ChunkPos{-3, 2}, SubChunkLimit: protocol.Option(int32(9)), RawPayload: []byte{3}}
	buf := new(bytes.Buffer)
	p.ConvertFromLatest(source, nil)[0].Marshal(p.NewWriter(buf, 0))
	want := []byte{5, 4, 0, 0xfe, 0xff, 0xff, 0xff, 0x0f, 9, 0, 0, 1, 3}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("limited chunk = %x, want %x", buf.Bytes(), want)
	}
	in := p.Packets(false)[packet.IDLevelChunk]()
	in.Marshal(p.NewReader(buf, 0, true))
	got := p.ConvertToLatest(in, nil)[0].(*packet.LevelChunk)
	if limit, present := got.SubChunkLimit.Value(); buf.Len() != 0 || !present || limit != 9 || got.Position != source.Position {
		t.Fatalf("limited chunk decoded as %#v with %d bytes left", got, buf.Len())
	}
}
