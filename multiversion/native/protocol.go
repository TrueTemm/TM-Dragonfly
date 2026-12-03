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

package native

import (
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

const proto = uint32(protocol.CurrentProtocol)

type Protocol struct{}

func (Protocol) ID() int32 { return protocol.CurrentProtocol }

func (Protocol) Ver() string { return protocol.CurrentVersion }

func (Protocol) Packets(listener bool) packet.Pool {
	p := packet.NewClientPool()
	if !listener {
		p = packet.NewServerPool()
		p[packet.IDClientboundUpdateSoundData] = func() packet.Packet { return &UpdateSoundData{} }
	}
	p[packet.IDStructureBlockUpdate] = func() packet.Packet { return &StructureBlockUpdate{} }
	return p
}

func (Protocol) NewReader(r minecraft.ByteReader, shieldID int32, enableLimits bool) protocol.IO {
	return Reader{Reader: protocol.NewReader(r, shieldID, enableLimits)}
}

func (Protocol) NewWriter(w minecraft.ByteWriter, shieldID int32) protocol.IO {
	return Writer{Writer: protocol.NewWriter(w, shieldID)}
}

func (Protocol) ConvertToLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	switch pk := pk.(type) {
	case *UpdateSoundData:
		return []packet.Packet{&pk.ClientboundUpdateSoundData}
	case *StructureBlockUpdate:
		return []packet.Packet{&pk.StructureBlockUpdate}
	}
	return convertToLatest(pk)
}

func (Protocol) ConvertFromLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	switch pk := pk.(type) {
	case *packet.ClientboundUpdateSoundData:
		return []packet.Packet{&UpdateSoundData{ClientboundUpdateSoundData: *pk}}
	case *packet.StructureBlockUpdate:
		return []packet.Packet{&StructureBlockUpdate{StructureBlockUpdate: *pk}}
	}
	return convertFromLatest(pk)
}

type Preview2223 struct{ Protocol }

func (Preview2223) ID() int32 { return 2223 }

func (Preview2223) Ver() string { return "1.26.60.29" }

func (p Preview2223) ConvertFromLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	out := p.Protocol.ConvertFromLatest(pk, conn)
	if sg, ok := out[0].(*packet.StartGame); ok {
		sg.BaseGameVersion, sg.GameVersion = p.Ver(), p.Ver()
	}
	return out
}

type UpdateSoundData struct {
	packet.ClientboundUpdateSoundData
}

func (pk *UpdateSoundData) Marshal(io protocol.IO) {
	io.Uint64(&pk.ServerSoundHandle)
	index := uint32(pk.Update.Type)
	io.Varuint32(&index)
	if index > protocol.SoundDataUpdateResume {
		io.UnknownEnumOption(index, "sound data update variant")
		return
	}
	pk.Update.Marshal(io)
	if index != uint32(pk.Update.Type) {
		io.InvalidValue(pk.Update.Type, "sound data update type", "does not match variant")
	}
}
