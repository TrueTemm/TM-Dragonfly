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
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type startGame struct{ packet.StartGame }

func (pk *startGame) Marshal(io protocol.IO) {
	wire := startGameIO{IO: io, migration: &pk.EditorLevelMigrationVersion}
	if reader, ok := io.(sliceReader); ok {
		pk.StartGame.Marshal(startGameReader{startGameIO: wire, sliceReader: reader})
		return
	}
	pk.StartGame.Marshal(wire)
}

type sliceReader interface {
	SliceLength(value, max uint32)
}

type startGameReader struct {
	startGameIO
	sliceReader
}

type startGameIO struct {
	protocol.IO
	migration *int8
}

func (io startGameIO) Int8(value *int8) {
	if value != io.migration {
		io.IO.Int8(value)
	}
}

type levelChunk struct{ packet.LevelChunk }

func (pk *levelChunk) Marshal(io protocol.IO) {
	wire := levelChunkIO{IO: io, biomeUpdate: &pk.ClientBiomeUpdate}
	if reader, ok := io.(sliceReader); ok {
		pk.LevelChunk.Marshal(levelChunkReader{levelChunkIO: wire, sliceReader: reader})
		return
	}
	pk.LevelChunk.Marshal(wire)
}

type levelChunkReader struct {
	levelChunkIO
	sliceReader
}

type levelChunkIO struct {
	protocol.IO
	biomeUpdate *bool
}

func (io levelChunkIO) Bool(value *bool) {
	if value != io.biomeUpdate {
		io.IO.Bool(value)
	}
}

type matchmakingState struct {
	packet.ClientboundMatchmakingState
}

func (pk *matchmakingState) Marshal(io protocol.IO) {
	io.Uint8(&pk.State)
	if pk.State > packet.MatchmakingStateMatchFound {
		io.UnknownEnumOption(pk.State, "matchmaking state")
		return
	}
	io.String(&pk.DestinationName)
}

type updateSound struct {
	packet.ClientboundUpdateSoundData
}

func (pk *updateSound) Marshal(io protocol.IO) {
	io.Uint64(&pk.ServerSoundHandle)
	pk.Update.Marshal(soundUpdateIO{IO: io, kind: &pk.Update.Type})
	for range 6 { // repeated variant before the binding fix
		value := pk.Update
		value.Marshal(soundUpdateIO{IO: io, kind: &value.Type})
		if value != pk.Update {
			io.InvalidValue(value, "sound data update", "variants differ")
			return
		}
	}
}

type soundUpdateIO struct {
	protocol.IO
	kind *uint8
}

func (io soundUpdateIO) Uint8(value *uint8) {
	if value != io.kind {
		io.IO.Uint8(value)
		return
	}
	kind := uint32(*value)
	io.Varuint32(&kind)
	if kind > protocol.SoundDataUpdateResume {
		io.UnknownEnumOption(kind, "sound data update type")
		return
	}
	*value = uint8(kind)
}
