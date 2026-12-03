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
	"github.com/df-mc/dragonfly/multiversion/native"
	"github.com/df-mc/dragonfly/multiversion/v2193"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type Protocol struct {
	native.Protocol
	Version int32
}

func (p Protocol) ID() int32 {
	switch p.Version {
	case 2207, 2208, 2211:
		return p.Version
	default:
		return 2216
	}
}

func (p Protocol) Ver() string {
	switch p.ID() {
	case 2207:
		return "1.26.60.21"
	case 2208:
		return "1.26.60.23"
	case 2211:
		return "1.26.60.25"
	default:
		return "1.26.60.28"
	}
}

func (p Protocol) Packets(listener bool) packet.Pool {
	pool := p.Protocol.Packets(listener)
	if !listener {
		pool[packet.IDAddActor] = func() packet.Packet { return &addActor{} }
		pool[packet.IDAddPlayer] = func() packet.Packet { return &addPlayer{} }
		if p.ID() < 2216 {
			pool[packet.IDStartGame] = func() packet.Packet { return &startGame{} }
			pool[packet.IDClientboundMatchmakingState] = func() packet.Packet { return &matchmakingState{} }
			delete(pool, packet.IDSetPassengerOfBlock)
		}
		if p.ID() < 2211 {
			pool[packet.IDClientboundUpdateSoundData] = func() packet.Packet { return &updateSound{} }
		}
		if p.ID() == 2207 {
			pool[packet.IDLevelChunk] = func() packet.Packet { return &levelChunk{} }
		}
	}
	delete(pool, packet.IDServerboundCursorItemDrag)
	delete(pool, packet.IDClientboundPlayAudioContent)
	delete(pool, packet.IDServerboundRegisterAudioContent)
	return pool
}

func (Protocol) NewReader(r minecraft.ByteReader, shieldID int32, enableLimits bool) protocol.IO {
	return reader{Reader: native.Reader{Reader: protocol.NewReader(r, shieldID, enableLimits)}}
}

func (Protocol) NewWriter(w minecraft.ByteWriter, shieldID int32) protocol.IO {
	return writer{Writer: native.Writer{Writer: protocol.NewWriter(w, shieldID)}}
}

func (p Protocol) ConvertToLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	switch pk := pk.(type) {
	case *addActor:
		return []packet.Packet{&pk.AddActor}
	case *addPlayer:
		return []packet.Packet{&pk.AddPlayer}
	case *startGame:
		return []packet.Packet{&pk.StartGame}
	case *levelChunk:
		return []packet.Packet{&pk.LevelChunk}
	case *matchmakingState:
		return []packet.Packet{&pk.ClientboundMatchmakingState}
	case *updateSound:
		return []packet.Packet{&pk.ClientboundUpdateSoundData}
	}
	return p.Protocol.ConvertToLatest(pk, conn)
}

func (p Protocol) ConvertFromLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	out := p.Protocol.ConvertFromLatest(pk, conn)
	switch pk := out[0].(type) {
	case *packet.AddActor:
		return []packet.Packet{&addActor{AddActor: *pk}}
	case *packet.AddPlayer:
		return []packet.Packet{&addPlayer{AddPlayer: *pk}}
	case *packet.StartGame:
		pk.BaseGameVersion, pk.GameVersion = p.Ver(), p.Ver()
		if p.ID() < 2216 {
			return []packet.Packet{&startGame{StartGame: *pk}}
		}
	case *packet.LevelChunk:
		if p.ID() == 2207 {
			return []packet.Packet{&levelChunk{LevelChunk: *pk}}
		}
	case *packet.ClientboundMatchmakingState:
		if p.ID() < 2216 {
			if pk.State > packet.MatchmakingStateMatchFound {
				return nil
			}
			return []packet.Packet{&matchmakingState{ClientboundMatchmakingState: *pk}}
		}
	case *native.UpdateSoundData:
		if p.ID() < 2211 {
			return []packet.Packet{&updateSound{ClientboundUpdateSoundData: pk.ClientboundUpdateSoundData}}
		}
	case *packet.SetPassengerOfBlock:
		if p.ID() < 2216 {
			return nil
		}
	case *packet.ClientboundPlayAudioContent, *packet.ServerboundCursorItemDrag, *packet.ServerboundRegisterAudioContent:
		return nil
	}
	return out
}

type reader struct{ native.Reader }

type writer struct{ native.Writer }

func (r reader) StackRequestAction(action *protocol.StackRequestAction) {
	var variant uint32
	var legacyID uint8
	r.Varuint32(&variant)
	r.Uint8(&legacyID)
	if variant > 17 || legacyID != actionID(uint8(variant)) {
		r.UnknownEnumOption(variant, "stack request action")
		return
	}
	*action, _ = v2193.NewAction(uint8(variant))
	(*action).Marshal(r)
}

func (w writer) StackRequestAction(action *protocol.StackRequestAction) {
	index, ok := v2193.ActionIndex(*action)
	if !ok {
		w.UnknownEnumOption(*action, "stack request action")
		return
	}
	variant, legacyID := uint32(index), actionID(index)
	w.Varuint32(&variant)
	w.Uint8(&legacyID)
	(*action).Marshal(w)
}

func actionID(index uint8) uint8 {
	if index >= 7 {
		return index + 2 // unused container actions
	}
	return index
}

type addActor struct{ packet.AddActor }

func (pk *addActor) Marshal(io protocol.IO) {
	io.ActorUniqueID(&pk.EntityUniqueID)
	io.ActorRuntimeID(&pk.EntityRuntimeID)
	io.String(&pk.EntityType)
	io.Vec3(&pk.Position)
	io.Vec3(&pk.Velocity)
	io.Float32(&pk.Pitch)
	io.Float32(&pk.Yaw)
	io.Float32(&pk.HeadYaw)
	io.Float32(&pk.BodyYaw)
	protocol.Slice(io, &pk.Attributes)
	io.EntityMetadata(&pk.EntityMetadata)
	protocol.Single(io, &pk.EntityProperties)
	protocol.Slice(io, &pk.EntityLinks)
}

type addPlayer struct{ packet.AddPlayer }

func (pk *addPlayer) Marshal(io protocol.IO) {
	io.UUID(&pk.UUID)
	io.String(&pk.Username)
	io.ActorRuntimeID(&pk.EntityRuntimeID)
	io.String(&pk.PlatformChatID)
	io.Vec3(&pk.Position)
	io.Vec3(&pk.Velocity)
	io.Float32(&pk.Pitch)
	io.Float32(&pk.Yaw)
	io.Float32(&pk.HeadYaw)
	io.ItemInstance(&pk.HeldItem)
	io.Varint32(&pk.GameType)
	io.EntityMetadata(&pk.EntityMetadata)
	protocol.Single(io, &pk.EntityProperties)
	protocol.Single(io, &pk.AbilityData)
	protocol.Slice(io, &pk.EntityLinks)
	io.String(&pk.DeviceID)
	io.Int32(&pk.BuildPlatform)
}
