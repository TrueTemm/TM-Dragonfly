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
	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type text2250 struct {
	packet.Text
	queue protocol.Optional[bool]
}

func (pk *text2250) Marshal(io protocol.IO) {
	wire := text2250IO{IO: io, packet: pk}
	if reader, ok := io.(sliceReader); ok {
		pk.Text.Marshal(text2250Reader{text2250IO: wire, sliceReader: reader})
		return
	}
	pk.Text.Marshal(wire)
}

type text2250Reader struct {
	text2250IO
	sliceReader
}

type text2250IO struct {
	protocol.IO
	packet *text2250
}

func (io text2250IO) String(value *string) {
	if value == &io.packet.XUID {
		switch io.packet.TextType {
		case packet.TextTypeTranslation, packet.TextTypePopup, packet.TextTypeJukeboxPopup:
			protocol.OptionalFunc(io, &io.packet.queue, io.Bool)
		}
	}
	io.IO.String(value)
}

type playSound2250 struct {
	packet.PlaySound
	startDelay        protocol.Optional[float32]
	attachRuntimeID   protocol.Optional[uint64]
	withAttachOptions bool
}

func (pk *playSound2250) Marshal(io protocol.IO) {
	pk.PlaySound.Marshal(io)
	protocol.OptionalFunc(io, &pk.startDelay, io.Float32)
	if pk.withAttachOptions {
		protocol.OptionalFunc(io, &pk.attachRuntimeID, io.Varuint64)
	}
}

type playAudio2250 struct {
	packet.ClientboundPlayAudioContent
	startDelay        protocol.Optional[float32]
	attachRuntimeID   protocol.Optional[uint64]
	fadeOut           protocol.Optional[float32]
	withAttachOptions bool
	withFadeOut       bool
}

func (pk *playAudio2250) Marshal(io protocol.IO) {
	io.String(&pk.SharedMetadata)
	io.String(&pk.PlaybackContent)
	io.String(&pk.PlaybackType)
	sound := playSound2250{
		PlaySound: pk.Sound, startDelay: pk.startDelay, attachRuntimeID: pk.attachRuntimeID,
		withAttachOptions: pk.withAttachOptions,
	}
	sound.Marshal(io)
	pk.Sound, pk.startDelay, pk.attachRuntimeID = sound.PlaySound, sound.startDelay, sound.attachRuntimeID
	if pk.withFadeOut {
		protocol.OptionalFunc(io, &pk.fadeOut, io.Float32)
	}
}

type transfer2250 struct {
	packet.Transfer
	settings protocol.Optional[transferSettings]
}

func (pk *transfer2250) Marshal(io protocol.IO) {
	pk.Transfer.Marshal(io)
	protocol.OptionalMarshaler(io, &pk.settings)
}

type transferSettings struct {
	title, body, cancelText                  protocol.Optional[string]
	titleVisible, bodyVisible, cancelVisible protocol.Optional[bool]
	cancelDelay                              protocol.Optional[float32]
}

func (settings *transferSettings) Marshal(io protocol.IO) {
	protocol.OptionalFunc(io, &settings.title, io.String)
	protocol.OptionalFunc(io, &settings.body, io.String)
	protocol.OptionalFunc(io, &settings.titleVisible, io.Bool)
	protocol.OptionalFunc(io, &settings.bodyVisible, io.Bool)
	protocol.OptionalFunc(io, &settings.cancelText, io.String)
	protocol.OptionalFunc(io, &settings.cancelVisible, io.Bool)
	protocol.OptionalFunc(io, &settings.cancelDelay, io.Float32)
}

type addActor2250 struct {
	packet.AddActor
	blockType    uint64
	packUUID     uuid.UUID
	withPackUUID bool
}

func (pk *addActor2250) Marshal(io protocol.IO) {
	pk.AddActor.Marshal(io)
	if _, ok := pk.PassengerOfBlock.Value(); ok {
		io.Uint64(&pk.blockType)
		if pk.withPackUUID {
			io.UUID(&pk.packUUID)
		}
	}
}

type addPlayer2250 struct {
	packet.AddPlayer
	blockType    uint64
	packUUID     uuid.UUID
	withPackUUID bool
}

func (pk *addPlayer2250) Marshal(io protocol.IO) {
	wire := addPlayer2250IO{IO: io, packet: pk}
	if reader, ok := io.(sliceReader); ok {
		pk.AddPlayer.Marshal(addPlayer2250Reader{addPlayer2250IO: wire, sliceReader: reader})
		return
	}
	pk.AddPlayer.Marshal(wire)
}

type addPlayer2250Reader struct {
	addPlayer2250IO
	sliceReader
}

type addPlayer2250IO struct {
	protocol.IO
	packet *addPlayer2250
}

func (io addPlayer2250IO) String(value *string) {
	if value == &io.packet.DeviceID {
		if _, ok := io.packet.PassengerOfBlock.Value(); ok {
			io.Uint64(&io.packet.blockType)
			if io.packet.withPackUUID {
				io.UUID(&io.packet.packUUID)
			}
		}
	}
	io.IO.String(value)
}

type passenger2250 struct {
	packet.SetPassengerOfBlock
	blockType    uint64
	packUUID     uuid.UUID
	withPackUUID bool
}

func (pk *passenger2250) Marshal(io protocol.IO) {
	pk.SetPassengerOfBlock.Marshal(io)
	if _, ok := pk.Data.Value(); ok {
		io.Uint64(&pk.blockType)
		if pk.withPackUUID {
			io.UUID(&pk.packUUID)
		}
	}
}

const (
	idToggleArmour = 364
	idMusicFailure = 365
)

type toggleArmour struct {
	hide bool
}

func (*toggleArmour) ID() uint32 { return idToggleArmour }

func (pk *toggleArmour) Marshal(io protocol.IO) { io.Bool(&pk.hide) }

type musicFailure struct {
	failures []musicFailureEntry
}

func (*musicFailure) ID() uint32 { return idMusicFailure }

func (pk *musicFailure) Marshal(io protocol.IO) {
	protocol.Slice(io, &pk.failures)
}

type musicFailureEntry struct {
	state       uint8
	description string
}

func (entry *musicFailureEntry) Marshal(io protocol.IO) {
	musicState(io, &entry.state)
	io.String(&entry.description)
	if len(entry.description) > 65536 {
		io.InvalidValue(len(entry.description), "music failure description", "too long")
	}
}
