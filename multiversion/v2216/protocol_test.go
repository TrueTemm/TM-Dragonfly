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

package v2216

import (
	"bytes"
	"testing"

	"github.com/df-mc/dragonfly/multiversion/native"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestSpawnPacketsOmitBlockPassenger(t *testing.T) {
	p := Protocol{}
	for _, source := range []packet.Packet{
		&packet.AddActor{EntityRuntimeID: 1, EntityType: "minecraft:pig"},
		&packet.AddPlayer{EntityRuntimeID: 2, Username: "Alex", DeviceID: "device", BuildPlatform: 7},
	} {
		stable, preview := new(bytes.Buffer), new(bytes.Buffer)
		source.Marshal((native.Protocol{}).NewWriter(stable, 0))
		out := p.ConvertFromLatest(source, nil)[0]
		out.Marshal(p.NewWriter(preview, 0))

		want := stable.Bytes()
		offset := len(want) - 1
		if source.ID() == packet.IDAddPlayer {
			offset -= 11 // device string and platform
		}
		want = append(append([]byte(nil), want[:offset]...), want[offset+1:]...)
		if !bytes.Equal(preview.Bytes(), want) {
			t.Fatalf("packet %d = %x, want %x", source.ID(), preview.Bytes(), want)
		}
		in := p.Packets(false)[source.ID()]()
		in.Marshal(p.NewReader(preview, 0, true))
		if preview.Len() != 0 || p.ConvertToLatest(in, nil)[0].ID() != source.ID() {
			t.Fatalf("packet %d did not round trip", source.ID())
		}
	}
}

func TestEarlyPreviewWire(t *testing.T) {
	p := Protocol{Version: 2207}
	old, newer := new(bytes.Buffer), new(bytes.Buffer)
	level := &packet.LevelChunk{RawPayload: []byte{1, 2, 3}, ClientBiomeUpdate: true}
	level.Marshal((Protocol{}).NewWriter(newer, 0))
	out := p.ConvertFromLatest(level, nil)[0]
	out.Marshal(p.NewWriter(old, 0))
	want := newer.Bytes()[:newer.Len()-1] // biome update flag follows the payload
	if !bytes.Equal(old.Bytes(), want) {
		t.Fatalf("chunk = %x, want %x", old.Bytes(), want)
	}
	in := p.Packets(false)[packet.IDLevelChunk]()
	in.Marshal(p.NewReader(old, 0, true))
	got := p.ConvertToLatest(in, nil)[0].(*packet.LevelChunk)
	if old.Len() != 0 || got.ClientBiomeUpdate || !bytes.Equal(got.RawPayload, level.RawPayload) {
		t.Fatalf("chunk decoded as %#v", got)
	}

	sound := &packet.ClientboundUpdateSoundData{
		ServerSoundHandle: 5, Update: protocol.SoundDataUpdate{Type: protocol.SoundDataUpdateSetPitch, Pitch: 0.5},
	}
	buf := new(bytes.Buffer)
	p.ConvertFromLatest(sound, nil)[0].Marshal(p.NewWriter(buf, 0))
	repeated := []byte{2, 0, 0, 0, 0x3f}
	want = append([]byte{5, 0, 0, 0, 0, 0, 0, 0}, bytes.Repeat(repeated, 7)...)
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("sound = %x, want %x", buf.Bytes(), want)
	}
	in = p.Packets(false)[packet.IDClientboundUpdateSoundData]()
	in.Marshal(p.NewReader(buf, 0, true))
	if buf.Len() != 0 || *p.ConvertToLatest(in, nil)[0].(*packet.ClientboundUpdateSoundData) != *sound {
		t.Fatal("sound did not round trip")
	}
}
