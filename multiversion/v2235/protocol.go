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
	"github.com/df-mc/dragonfly/multiversion/native"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

const Proto = 2235

type Protocol struct {
	native.Protocol
	Version int32
}

func (p Protocol) ID() int32 {
	switch p.Version {
	case 2238, 2239:
		return p.Version
	default:
		return Proto
	}
}

func (p Protocol) Ver() string {
	switch p.ID() {
	case 2238:
		return "1.26.70.21"
	case 2239:
		return "1.26.70.22"
	default:
		return "1.26.70.20"
	}
}

func (p Protocol) Packets(listener bool) packet.Pool {
	pool := p.Protocol.Packets(listener)
	delete(pool, packet.IDAddVolumeEntity)
	delete(pool, packet.IDRemoveVolumeEntity)
	pool[idChat] = func() packet.Packet { return &chat{} }
	pool[packet.IDCommandBlockUpdate] = func() packet.Packet { return &commandBlockUpdate{} }
	pool[packet.IDStructureBlockUpdate] = func() packet.Packet { return &structureBlockUpdate{} }
	if p.ID() >= 2238 {
		if listener {
			pool[IDMusicPlaybackRequest] = func() packet.Packet { return &MusicPlaybackRequest{} }
		} else {
			pool[idMusicPlaybackResponse] = func() packet.Packet { return &MusicPlaybackResponse{} }
		}
	}
	if !listener {
		if p.ID() >= 2239 {
			pool[packet.IDResourcePackStack] = func() packet.Packet { return &resourcePackStack{} }
		}
		pool[packet.IDStartGame] = func() packet.Packet { return &startGame{} }
		pool[packet.IDCommandOutput] = func() packet.Packet { return &commandOutput{} }
	}
	return pool
}

func (p Protocol) ConvertToLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	switch pk := pk.(type) {
	case *startGame:
		return []packet.Packet{&pk.StartGame}
	case *commandOutput:
		out := pk.CommandOutput
		out.OutputMessages = make([]protocol.CommandOutputMessage, len(pk.messages))
		for i, message := range pk.messages {
			out.OutputMessages[i] = message.CommandOutputMessage
		}
		return []packet.Packet{&out}
	case *commandBlockUpdate:
		return []packet.Packet{&pk.CommandBlockUpdate}
	case *structureBlockUpdate:
		return []packet.Packet{&pk.StructureBlockUpdate.StructureBlockUpdate}
	case *resourcePackStack:
		return []packet.Packet{&pk.ResourcePackStack}
	case *chat:
		return nil // managed chat is disabled
	}
	return p.Protocol.ConvertToLatest(pk, conn)
}

func (p Protocol) ConvertFromLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	out := p.Protocol.ConvertFromLatest(pk, conn)
	switch pk := out[0].(type) {
	case *packet.StartGame:
		pk.BaseGameVersion, pk.GameVersion = p.Ver(), p.Ver()
		return []packet.Packet{&startGame{StartGame: *pk}}
	case *packet.ResourcePackStack:
		stack := *pk
		stack.BaseGameVersion = p.Ver()
		if p.ID() >= 2239 {
			var flags uint8
			if stack.IncludeEditorPacks {
				flags = 1 // core editor packs
			}
			return []packet.Packet{&resourcePackStack{ResourcePackStack: stack, editorPacks: flags}}
		}
		return []packet.Packet{&stack}
	case *packet.CommandOutput:
		output := &commandOutput{CommandOutput: *pk, messages: make([]commandMessage, len(pk.OutputMessages))}
		for i, message := range pk.OutputMessages {
			output.messages[i].CommandOutputMessage = message
		}
		return []packet.Packet{output}
	case *packet.CommandBlockUpdate:
		return []packet.Packet{&commandBlockUpdate{CommandBlockUpdate: *pk}}
	case *native.StructureBlockUpdate:
		return []packet.Packet{&structureBlockUpdate{StructureBlockUpdate: *pk}}
	case *MusicPlaybackResponse:
		if p.ID() < 2238 {
			return nil
		}
	case *packet.AddVolumeEntity, *packet.RemoveVolumeEntity:
		return nil
	}
	return out
}

type startGame struct {
	packet.StartGame
	managedChat protocol.Optional[bool]
}

func (pk *startGame) Marshal(io protocol.IO) {
	wire := startGameIO{IO: io, packet: pk}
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
	packet *startGame
}

func (io startGameIO) String(value *string) {
	if value == &io.packet.ServerID {
		if _, ok := io.packet.ServerJoinInformation.Value(); ok {
			protocol.OptionalFunc(io, &io.packet.managedChat, io.Bool)
		}
	}
	io.IO.String(value)
}

type commandOutput struct {
	packet.CommandOutput
	messages []commandMessage
}

var outputTypes = [...]string{"none", "lastoutput", "silent", "alloutput", "dataset"}

func (pk *commandOutput) Marshal(io protocol.IO) {
	protocol.CommandOriginData(io, &pk.CommandOrigin)
	var kind string
	if int(pk.OutputType) < len(outputTypes) {
		kind = outputTypes[pk.OutputType]
	}
	io.String(&kind)
	for index, name := range outputTypes {
		if kind == name {
			pk.OutputType = byte(index)
			io.Uint32(&pk.SuccessCount)
			protocol.Slice(io, &pk.messages)
			protocol.OptionalFunc(io, &pk.DataSet, io.String)
			return
		}
	}
	io.UnknownEnumOption(kind, "command output type")
}

type commandMessage struct {
	protocol.CommandOutputMessage
	raw protocol.Optional[string]
}

func (message *commandMessage) Marshal(io protocol.IO) {
	message.CommandOutputMessage.Marshal(io)
	protocol.OptionalFunc(io, &message.raw, io.String)
}

type commandBlockUpdate struct {
	packet.CommandBlockUpdate
	rawOutput bool
}

func (pk *commandBlockUpdate) Marshal(io protocol.IO) {
	pk.CommandBlockUpdate.Marshal(io)
	io.Bool(&pk.rawOutput)
}

type structureBlockUpdate struct {
	native.StructureBlockUpdate
	keepVoid bool
}

func (pk *structureBlockUpdate) Marshal(io protocol.IO) {
	pk.StructureBlockUpdate.Marshal(io)
	io.Bool(&pk.keepVoid)
}

const idChat = 361

type chat struct {
	keyID, senderID, roomID, messageID, scanText, redactedText, signature string
	formatting                                                            protocol.Optional[chatFormatting]
}

func (*chat) ID() uint32 { return idChat }

func (pk *chat) Marshal(io protocol.IO) {
	io.String(&pk.keyID)
	io.String(&pk.senderID)
	io.String(&pk.roomID)
	io.String(&pk.messageID)
	io.String(&pk.scanText)
	io.String(&pk.redactedText)
	io.String(&pk.signature)
	protocol.OptionalMarshaler(io, &pk.formatting)
}

type chatFormatting struct {
	namePrefix, namePostfix, messagePrefix, messagePostfix protocol.Optional[string]
}

func (f *chatFormatting) Marshal(io protocol.IO) {
	protocol.OptionalFunc(io, &f.namePrefix, io.String)
	protocol.OptionalFunc(io, &f.namePostfix, io.String)
	protocol.OptionalFunc(io, &f.messagePrefix, io.String)
	protocol.OptionalFunc(io, &f.messagePostfix, io.String)
}
