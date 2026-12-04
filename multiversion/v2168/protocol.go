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
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"

	"github.com/df-mc/dragonfly/multiversion/v2169"
	"github.com/df-mc/dragonfly/multiversion/v786"
	"github.com/df-mc/dragonfly/multiversion/v800"
)

type Protocol struct{ PreviewVersion int32 }

func (p Protocol) ID() int32 {
	switch p.PreviewVersion {
	case 2138, 2144, 2164:
		return p.PreviewVersion
	default:
		return 2168
	}
}

func (p Protocol) Ver() string {
	switch p.ID() {
	case 2138:
		return "1.26.40.24"
	case 2144:
		return "1.26.40.26"
	case 2164:
		return "1.26.40.27"
	default:
		return "1.26.44"
	}
}

func (p Protocol) Packets(listener bool) packet.Pool {
	var pool packet.Pool
	if listener {
		pool = NewClientPool()
	} else {
		pool = NewServerPool()
	}
	if usesEarlyPreviewPackets(uint32(p.ID())) {
		pool[packet.IDResourcePacksInfo] = func() packet.Packet { return &resourcePacksInfo{} }
		pool[packet.IDStartGame] = func() packet.Packet { return &startGame2144{} }
		pool[packet.IDLevelChunk] = func() packet.Packet { return &v786.LevelChunk{} }
		pool[packet.IDMoveActorDelta] = func() packet.Packet { return &v786.MoveActorDelta{} }
		pool[packet.IDPlayerList] = func() packet.Packet { return &v800.PlayerList{} }
		pool[packet.IDPlayerAuthInput] = func() packet.Packet { return &playerAuthInput2144{} }
	}
	if p.ID() == 2138 {
		pool[packet.IDTransfer] = func() packet.Packet { return &transfer2138{} }
	}
	return pool
}

func (p Protocol) NewReader(r minecraft.ByteReader, shieldID int32, enableLimits bool) protocol.IO {
	return v2169.Reader2169{Reader: protocol.NewReader(r, shieldID, enableLimits), Proto: uint32(p.ID())}
}

func (p Protocol) NewWriter(w minecraft.ByteWriter, shieldID int32) protocol.IO {
	return v2169.Writer2169{Writer: protocol.NewWriter(w, shieldID), Proto: uint32(p.ID())}
}

func (p Protocol) ConvertToLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	if out, ok := ToLatestShared(uint32(p.ID()), pk); ok {
		return out
	}
	return []packet.Packet{pk}
}

func (p Protocol) ConvertFromLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	if out, ok := FromLatestShared(uint32(p.ID()), pk); ok {
		return out
	}
	return []packet.Packet{pk}
}
