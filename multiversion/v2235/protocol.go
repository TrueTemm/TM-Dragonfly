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
	case 2238, 2239, 2250, 2259, 2269, 2272:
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
	case 2250:
		return "1.26.70.23"
	case 2259:
		return "1.26.71"
	case 2269:
		return "1.27.0.20"
	case 2272:
		return "1.27.0.22"
	default:
		return "1.26.70.20"
	}
}

func (p Protocol) Packets(listener bool) packet.Pool {
	pool := p.Protocol.Packets(listener)
	delete(pool, packet.IDAddVolumeEntity)
	delete(pool, packet.IDRemoveVolumeEntity)
	pool[idChat] = func() packet.Packet { return &chat{roomOutsideSignature: p.ID() >= 2259} }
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
		pool[packet.IDStartGame] = func() packet.Packet { return &startGame{withGlobalChat: p.ID() >= 2272} }
		pool[packet.IDCommandOutput] = func() packet.Packet { return &commandOutput{} }
	}
	if p.ID() >= 2250 {
		pool[packet.IDText] = func() packet.Packet { return &text2250{} }
		delete(pool, packet.IDServerBoundDataStore)
		delete(pool, packet.IDClientBoundDataStore)
		if listener {
			pool[idToggleArmour] = func() packet.Packet { return &toggleArmour{} }
		} else {
			pool[packet.IDAddActor] = func() packet.Packet { return &addActor2250{withPackUUID: p.ID() >= 2259} }
			pool[packet.IDAddPlayer] = func() packet.Packet { return &addPlayer2250{withPackUUID: p.ID() >= 2259} }
			pool[packet.IDSetPassengerOfBlock] = func() packet.Packet { return &passenger2250{withPackUUID: p.ID() >= 2259} }
			pool[packet.IDPlaySound] = func() packet.Packet { return &playSound2250{withAttachOptions: p.ID() >= 2259} }
			pool[packet.IDTransfer] = func() packet.Packet { return &transfer2250{} }
			pool[packet.IDClientboundPlayAudioContent] = func() packet.Packet {
				return &playAudio2250{withAttachOptions: p.ID() >= 2259, withFadeOut: p.ID() >= 2269}
			}
			pool[idMusicFailure] = func() packet.Packet { return &musicFailure{} }
		}
	}
	if p.ID() >= 2259 {
		pool[idVirtualContainerClose] = func() packet.Packet { return &virtualContainerClose{} }
		if !listener {
			pool[packet.IDNetworkSettings] = func() packet.Packet { return &networkSettings2259{} }
			pool[idVirtualContainerOpen] = func() packet.Packet { return &virtualContainerOpen{} }
		}
	}
	if p.ID() == 2269 && !listener {
		pool[packet.IDResourcePacksInfo] = func() packet.Packet { return &resourcePacksInfo2269{} }
	}
	if p.ID() >= 2269 {
		delete(pool, packet.IDMotionPredictionHints)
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
	case *resourcePacksInfo2269:
		return []packet.Packet{&pk.ResourcePacksInfo}
	case *resourcePackStack:
		return []packet.Packet{&pk.ResourcePackStack}
	case *text2250:
		return []packet.Packet{&pk.Text}
	case *playSound2250:
		return []packet.Packet{&pk.PlaySound}
	case *playAudio2250:
		return []packet.Packet{&pk.ClientboundPlayAudioContent}
	case *transfer2250:
		return []packet.Packet{&pk.Transfer}
	case *addActor2250:
		return []packet.Packet{&pk.AddActor}
	case *addPlayer2250:
		return []packet.Packet{&pk.AddPlayer}
	case *passenger2250:
		return []packet.Packet{&pk.SetPassengerOfBlock}
	case *networkSettings2259:
		return []packet.Packet{&pk.NetworkSettings}
	case *musicFailure, *toggleArmour, *virtualContainerOpen, *virtualContainerClose:
		return nil
	case *chat:
		return nil // managed chat is disabled
	}
	return p.Protocol.ConvertToLatest(pk, conn)
}

func (p Protocol) ConvertFromLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	if p.ID() >= 2269 && pk.ID() == packet.IDMotionPredictionHints {
		return nil
	}
	if p.ID() >= 2259 {
		if settings, ok := pk.(*packet.NetworkSettings); ok {
			return []packet.Packet{&networkSettings2259{NetworkSettings: *settings}}
		}
	}
	out := p.Protocol.ConvertFromLatest(pk, conn)
	if p.ID() >= 2250 {
		switch pk := out[0].(type) {
		case *packet.Text:
			return []packet.Packet{&text2250{Text: *pk}}
		case *packet.PlaySound:
			return []packet.Packet{&playSound2250{PlaySound: *pk, withAttachOptions: p.ID() >= 2259}}
		case *packet.ClientboundPlayAudioContent:
			return []packet.Packet{&playAudio2250{
				ClientboundPlayAudioContent: *pk, withAttachOptions: p.ID() >= 2259, withFadeOut: p.ID() >= 2269,
			}}
		case *packet.Transfer:
			return []packet.Packet{&transfer2250{Transfer: *pk}}
		case *packet.AddActor:
			return []packet.Packet{&addActor2250{AddActor: *pk, withPackUUID: p.ID() >= 2259}}
		case *packet.AddPlayer:
			return []packet.Packet{&addPlayer2250{AddPlayer: *pk, withPackUUID: p.ID() >= 2259}}
		case *packet.SetPassengerOfBlock:
			return []packet.Packet{&passenger2250{SetPassengerOfBlock: *pk, withPackUUID: p.ID() >= 2259}}
		case *packet.ClientBoundDataStore, *packet.ServerBoundDataStore:
			return nil
		}
	}
	switch pk := out[0].(type) {
	case *packet.ResourcePacksInfo:
		if p.ID() == 2269 {
			return []packet.Packet{&resourcePacksInfo2269{ResourcePacksInfo: *pk}}
		}
	case *packet.StartGame:
		pk.BaseGameVersion, pk.GameVersion = p.Ver(), p.Ver()
		return []packet.Packet{&startGame{StartGame: *pk, withGlobalChat: p.ID() >= 2272}}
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
	managedChat    protocol.Optional[bool]
	globalChat     bool
	withGlobalChat bool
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
			protocol.OptionalFunc(io, &io.packet.managedChat, func(enabled *bool) {
				io.Bool(enabled)
				if io.packet.withGlobalChat {
					io.Bool(&io.packet.globalChat)
				}
			})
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
	authorName                                                            string
	room                                                                  protocol.Optional[string]
	formatting                                                            protocol.Optional[chatFormatting]
	roomOutsideSignature                                                  bool
}

func (*chat) ID() uint32 { return idChat }

func (pk *chat) Marshal(io protocol.IO) {
	io.String(&pk.keyID)
	io.String(&pk.senderID)
	if !pk.roomOutsideSignature {
		io.String(&pk.roomID)
	}
	io.String(&pk.messageID)
	io.String(&pk.scanText)
	io.String(&pk.redactedText)
	if pk.roomOutsideSignature {
		io.String(&pk.authorName)
	}
	io.String(&pk.signature)
	if pk.roomOutsideSignature {
		protocol.OptionalFunc(io, &pk.room, io.String)
	}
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
