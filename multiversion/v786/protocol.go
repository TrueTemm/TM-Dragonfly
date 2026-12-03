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
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type Protocol struct{ Preview24 bool }

func (p Protocol) ID() int32 {
	if p.Preview24 {
		return 785
	}
	return 786
}

func (p Protocol) Ver() string {
	if p.Preview24 {
		return "1.21.70.24"
	}
	return "1.21.73"
}

func (Protocol) Packets(listener bool) packet.Pool {
	if listener {
		return NewClientPool()
	}
	return NewServerPool()
}

func (p Protocol) NewReader(r minecraft.ByteReader, shieldID int32, enableLimits bool) protocol.IO {
	return Reader786{Reader: protocol.NewReader(r, shieldID, enableLimits), Proto: uint32(p.ID())}
}

func (p Protocol) NewWriter(w minecraft.ByteWriter, shieldID int32) protocol.IO {
	return Writer786{Writer: protocol.NewWriter(w, shieldID), Proto: uint32(p.ID())}
}

func (p Protocol) ConvertToLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	if out, ok := convertToLatest(uint32(p.ID()), pk); ok {
		return out
	}
	return []packet.Packet{pk}
}

func (p Protocol) ConvertFromLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	if out, ok := convertFromLatest(uint32(p.ID()), pk); ok {
		if p.Preview24 && len(out) == 1 {
			switch pk := out[0].(type) {
			case *StartGame:
				pk.BaseGameVersion, pk.GameVersion = p.Ver(), p.Ver()
			case *ResourcePackStack:
				pk.BaseGameVersion = p.Ver()
			}
		}
		return out
	}
	return []packet.Packet{pk}
}
