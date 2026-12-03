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
