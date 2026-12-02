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
