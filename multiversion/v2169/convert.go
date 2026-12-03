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
	"github.com/df-mc/dragonfly/multiversion/native"
	"github.com/df-mc/dragonfly/multiversion/v2193"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func FromLatestShared(proto uint32, pk packet.Packet) ([]packet.Packet, bool) {
	pk = native.FromLatestFor(proto, pk)[0] // block hashes
	if sg, ok := pk.(*packet.StartGame); ok {
		out := *sg
		version := gameVersion(proto)
		out.BaseGameVersion, out.GameVersion = version, version
		pk = &out
	}
	if out, ok := convertFromLatest(proto, pk); ok {
		return out, true
	}
	if w, ok := v2193.FromLatest(pk); ok {
		return []packet.Packet{w}, true
	}
	return []packet.Packet{pk}, true
}

func ToLatestShared(proto uint32, pk packet.Packet) ([]packet.Packet, bool) {
	if out, ok := convertToLatest(proto, pk); ok {
		pk = out[0]
	} else if w, ok := v2193.ToLatest(pk); ok {
		pk = w
	}
	return native.ToLatestFor(proto, pk), true
}

func convertFromLatest(proto uint32, pk packet.Packet) (out []packet.Packet, ok bool) {
	switch pk := pk.(type) {
	case *packet.BossEvent:
		return []packet.Packet{fromLatestBossEvent(pk)}, true
	case *packet.MoveActorDelta:
		if proto >= 2171 {
			return []packet.Packet{pk}, true
		}
		return []packet.Packet{fromLatestMoveActorDelta(pk)}, true
	case *packet.PlaySound:
		if proto == 2187 {
			return []packet.Packet{pk}, true
		}
		return []packet.Packet{fromLatestPlaySound(pk)}, true
	case *packet.SubChunk:
		return []packet.Packet{fromLatestSubChunk(pk)}, true
	case *packet.ItemStackResponse:
		if proto == 2187 {
			return nil, false
		}
		return []packet.Packet{fromLatestItemStackResponse(pk)}, true
	case *packet.PlayerAuthInput:
		if proto == 2187 {
			return []packet.Packet{pk}, true
		}
		return []packet.Packet{fromLatestPlayerAuthInput(pk)}, true
	case *packet.InventoryTransaction:
		return []packet.Packet{&InventoryTransaction{InventoryTransaction: *pk, compact: proto == 2187}}, true
	case *packet.ServerBoundDiagnostics:
		return []packet.Packet{&ServerBoundDiagnostics{ServerBoundDiagnostics: *pk, WithEntityLocation: proto >= 2177}}, true
	case *packet.CameraPresets:
		if proto < 2177 {
			return []packet.Packet{&cameraPresets{CameraPresets: *pk}}, true
		}
	case *packet.SetPlayerFurnaceOptions:
		if proto < 2177 {
			return nil, true
		}
	case *packet.DimensionData:
		if proto == 2187 {
			return nil, false
		}
		return []packet.Packet{&dimensionData{DimensionData: *pk}}, true
	case *packet.RecordStarted:
		if proto < 2187 {
			return nil, true
		}
	}
	return nil, false
}

func convertToLatest(proto uint32, pk packet.Packet) (out []packet.Packet, ok bool) {
	switch pk := pk.(type) {
	case *BossEvent:
		return []packet.Packet{toLatestBossEvent(pk)}, true
	case *MoveActorDelta:
		return []packet.Packet{toLatestMoveActorDelta(pk)}, true
	case *PlaySound:
		return []packet.Packet{toLatestPlaySound(pk)}, true
	case *SubChunk:
		return []packet.Packet{toLatestSubChunk(pk)}, true
	case *ItemStackResponse:
		return []packet.Packet{toLatestItemStackResponse(pk)}, true
	case *PlayerAuthInput:
		return []packet.Packet{toLatestPlayerAuthInput(pk)}, true
	case *InventoryTransaction:
		return []packet.Packet{toLatestInventoryTransaction(pk)}, true
	case *cameraPresets:
		return []packet.Packet{&pk.CameraPresets}, true
	case *dimensionData:
		return []packet.Packet{&pk.DimensionData}, true
	case *ServerBoundDiagnostics:
		return []packet.Packet{&pk.ServerBoundDiagnostics}, true
	}
	return nil, false
}
