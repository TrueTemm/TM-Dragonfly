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

package v2235

import (
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type resourcePackStack struct {
	packet.ResourcePackStack
	editorPacks uint8
}

func (pk *resourcePackStack) Marshal(io protocol.IO) {
	io.Bool(&pk.TexturePackRequired)
	protocol.Slice(io, &pk.TexturePacks)
	io.String(&pk.BaseGameVersion)
	protocol.SliceUint32Length(io, &pk.Experiments)
	io.Bool(&pk.ExperimentsPreviouslyToggled)
	io.Uint8(&pk.editorPacks)
	if pk.editorPacks&^3 != 0 {
		io.UnknownEnumOption(pk.editorPacks, "editor pack flags")
	}
	pk.IncludeEditorPacks = pk.editorPacks != 0
}

const (
	IDMusicPlaybackRequest  = 362
	idMusicPlaybackResponse = 363
)

type MusicPlaybackRequest struct {
	RequestID uint32
	SoundName string
}

func (*MusicPlaybackRequest) ID() uint32 { return IDMusicPlaybackRequest }

func (pk *MusicPlaybackRequest) Marshal(io protocol.IO) {
	io.Uint32(&pk.RequestID)
	io.String(&pk.SoundName)
	if len(pk.SoundName) == 0 || len(pk.SoundName) > 256 {
		io.InvalidValue(len(pk.SoundName), "music sound name", "length out of range")
	}
}

type MusicPlaybackResponse struct {
	RequestID                       uint32
	Source                          uint8
	SharedMetadata, PlaybackContent string
}

func (*MusicPlaybackResponse) ID() uint32 { return idMusicPlaybackResponse }

func (pk *MusicPlaybackResponse) Marshal(io protocol.IO) {
	io.Uint32(&pk.RequestID)
	musicState(io, &pk.Source)
	io.String(&pk.SharedMetadata)
	io.String(&pk.PlaybackContent)
	if len(pk.SharedMetadata) > 32768 || len(pk.PlaybackContent) > 32768 {
		io.InvalidValue(pk.RequestID, "music playback response", "signed content too long")
	}
}

func musicState(io protocol.IO, state *uint8) {
	value := uint32(*state)
	io.Varuint32(&value)
	if value > 3 {
		io.UnknownEnumOption(value, "music playback state")
		return
	}
	*state = uint8(value)
}
