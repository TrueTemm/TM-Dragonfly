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

package v786

import (
	"bytes"
	"testing"

	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestMoveActorDeltaPreservesPitch(t *testing.T) {
	latest := &packet.MoveActorDelta{
		EntityRuntimeID: 1,
		RotationX:       protocol.Option(float32(45)),
	}
	out := fromLatestMoveActorDelta(latest)
	buf := new(bytes.Buffer)
	out.Marshal(protocol.NewWriter(buf, 0))
	want := []byte{1, MoveActorDeltaFlagHasRotX, 0, 32}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("pitch update = %x, want %x", buf.Bytes(), want)
	}
	var in MoveActorDelta
	in.Marshal(protocol.NewReader(buf, 0, true))
	pitch, present := toLatestMoveActorDelta(&in).RotationX.Value()
	if buf.Len() != 0 || !present || pitch != 45 {
		t.Fatalf("pitch = %v, present = %v, remaining = %d", pitch, present, buf.Len())
	}
}

func TestMovementPredictionFlagsAndFlight(t *testing.T) {
	flags := protocol.NewBitset(protocol.EntityDataFlagCount)
	flags.Set(122)
	source := &packet.ClientMovementPredictionSync{ActorFlags: flags, Flying: true}
	for _, p := range []Protocol{{Preview24: true}, {}} {
		out := p.ConvertFromLatest(source, nil)[0]
		buf := new(bytes.Buffer)
		out.Marshal(p.NewWriter(buf, 0))
		in := p.Packets(false)[packet.IDClientMovementPredictionSync]()
		in.Marshal(p.NewReader(buf, 0, true))
		got := p.ConvertToLatest(in, nil)[0].(*packet.ClientMovementPredictionSync)
		if buf.Len() != 0 || got.ActorFlags.Len() != protocol.EntityDataFlagCount || !got.ActorFlags.Load(122) || got.Flying == p.Preview24 {
			t.Fatalf("protocol %d prediction decoded as %#v with %d bytes left", p.ID(), got, buf.Len())
		}
	}
}
