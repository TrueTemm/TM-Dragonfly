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

package v2169

import (
	"github.com/df-mc/dragonfly/multiversion/v2193"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type Protocol struct{ Version int32 }

func (p Protocol) ID() int32 {
	switch p.Version {
	case 2171, 2177, 2181, 2187:
		return p.Version
	default:
		return 2169
	}
}

func (p Protocol) Ver() string { return gameVersion(uint32(p.ID())) }

func gameVersion(id uint32) string {
	switch id {
	case 2138:
		return "1.26.40.24"
	case 2144:
		return "1.26.40.26"
	case 2164:
		return "1.26.40.27"
	case 2168:
		return "1.26.44"
	case 2171:
		return "1.26.50.20"
	case 2177:
		return "1.26.50.22"
	case 2181:
		return "1.26.50.24"
	case 2187:
		return "1.26.50.25"
	default:
		return "1.26.45"
	}
}

func (p Protocol) Packets(listener bool) packet.Pool {
	var pool packet.Pool
	if listener {
		pool = NewClientPool()
	} else {
		pool = NewServerPool()
	}
	if p.ID() >= 2171 {
		pool[packet.IDMoveActorDelta] = func() packet.Packet { return &packet.MoveActorDelta{} }
	}
	if p.ID() >= 2177 {
		pool[packet.IDCameraPresets] = func() packet.Packet { return &packet.CameraPresets{} }
		pool[packet.IDSetPlayerFurnaceOptions] = func() packet.Packet { return &packet.SetPlayerFurnaceOptions{} }
		pool[packet.IDServerBoundDiagnostics] = func() packet.Packet {
			return &ServerBoundDiagnostics{WithEntityLocation: true}
		}
	}
	if p.ID() == 2187 {
		pool[packet.IDDimensionData] = func() packet.Packet { return &v2193.DimensionData{} }
		pool[packet.IDInventoryTransaction] = func() packet.Packet { return &InventoryTransaction{compact: true} }
		pool[packet.IDItemStackResponse] = func() packet.Packet { return &v2193.ItemStackResponse2193{} }
		pool[packet.IDPlayerAuthInput] = func() packet.Packet { return &packet.PlayerAuthInput{} }
		pool[packet.IDPlaySound] = func() packet.Packet { return &packet.PlaySound{} }
		if !listener {
			pool[packet.IDRecordStarted] = func() packet.Packet { return &packet.RecordStarted{} }
		}
	}
	return pool
}

func (p Protocol) NewReader(r minecraft.ByteReader, shieldID int32, enableLimits bool) protocol.IO {
	return Reader2169{Reader: protocol.NewReader(r, shieldID, enableLimits), Proto: uint32(p.ID())}
}

func (p Protocol) NewWriter(w minecraft.ByteWriter, shieldID int32) protocol.IO {
	return Writer2169{Writer: protocol.NewWriter(w, shieldID), Proto: uint32(p.ID())}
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
