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

package native

import (
	"bytes"
	"testing"

	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestSoundUpdateWritesVariantAndType(t *testing.T) {
	for _, p := range []minecraft.Protocol{Protocol{}, Preview2223{}} {
		source := &packet.ClientboundUpdateSoundData{
			ServerSoundHandle: 5, Update: protocol.SoundDataUpdate{Type: protocol.SoundDataUpdateSetPitch, Pitch: 0.5},
		}
		buf := new(bytes.Buffer)
		p.ConvertFromLatest(source, nil)[0].Marshal(protocol.NewWriter(buf, 0))
		want := []byte{5, 0, 0, 0, 0, 0, 0, 0, 2, 2, 0, 0, 0, 0x3f}
		if !bytes.Equal(buf.Bytes(), want) {
			t.Fatalf("sound update = %x, want %x", buf.Bytes(), want)
		}
		wire := p.Packets(false)[packet.IDClientboundUpdateSoundData]()
		wire.Marshal(protocol.NewReader(buf, 0, true))
		if buf.Len() != 0 || *p.ConvertToLatest(wire, nil)[0].(*packet.ClientboundUpdateSoundData) != *source {
			t.Fatal("sound update did not round trip")
		}
	}
}
