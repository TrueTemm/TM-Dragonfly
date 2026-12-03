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

	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestStructureBlockFilteredNamePresence(t *testing.T) {
	p := Protocol{}
	for _, format := range []struct {
		filtered string
		prefix   []byte
	}{
		{"", []byte{0, 0, 0, 1, 'a', 0, 1, 'b'}},
		{"c", []byte{0, 0, 0, 1, 'a', 1, 1, 'c', 1, 'b'}},
	} {
		source := &packet.StructureBlockUpdate{
			StructureName: "a", FilteredStructureName: format.filtered, DataField: "b", Waterlogged: true,
		}
		buf := new(bytes.Buffer)
		p.ConvertFromLatest(source, nil)[0].Marshal(protocol.NewWriter(buf, 0))
		if !bytes.HasPrefix(buf.Bytes(), format.prefix) {
			t.Fatalf("structure prefix = %x, want %x", buf.Bytes(), format.prefix)
		}
		wire := p.Packets(true)[packet.IDStructureBlockUpdate]()
		wire.Marshal(protocol.NewReader(buf, 0, true))
		got := p.ConvertToLatest(wire, nil)[0].(*packet.StructureBlockUpdate)
		if buf.Len() != 0 || got.FilteredStructureName != format.filtered || got.DataField != "b" || !got.Waterlogged {
			t.Fatalf("structure decoded as %#v", got)
		}
	}
}
