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

type networkSettings2259 struct {
	packet.NetworkSettings
	recoveryProfile uint8
}

func (pk *networkSettings2259) Marshal(io protocol.IO) {
	pk.NetworkSettings.Marshal(io)
	io.Uint8(&pk.recoveryProfile)
	if pk.recoveryProfile > 2 {
		io.UnknownEnumOption(pk.recoveryProfile, "sctp recovery profile")
	}
}

const (
	idVirtualContainerOpen  = 366
	idVirtualContainerClose = 367
)

type virtualContainerOpen struct {
	containerID uint8
	sessionID   uint64
	title       string
	slots       []protocol.ItemInstance
}

func (*virtualContainerOpen) ID() uint32 { return idVirtualContainerOpen }

func (pk *virtualContainerOpen) Marshal(io protocol.IO) {
	io.Uint8(&pk.containerID)
	io.Varuint64(&pk.sessionID)
	io.String(&pk.title)
	count := uint32(len(pk.slots))
	io.Varuint32(&count)
	if pk.sessionID == 0 || count == 0 || count > 54 || len(pk.title) > 256 {
		io.InvalidValue(pk.sessionID, "virtual container", "invalid session, title or slot count")
		return
	}
	protocol.FuncSliceOfLen(io, count, &pk.slots, io.ItemInstance)
}

type virtualContainerClose struct {
	sessionID uint64
	kind      uint8
	cause     uint8
}

func (*virtualContainerClose) ID() uint32 { return idVirtualContainerClose }

func (pk *virtualContainerClose) Marshal(io protocol.IO) {
	io.Varuint64(&pk.sessionID)
	io.Uint8(&pk.kind)
	io.Uint8(&pk.cause)
	if pk.kind > 2 {
		io.UnknownEnumOption(pk.kind, "virtual container close kind")
	}
	if pk.cause > 7 {
		io.UnknownEnumOption(pk.cause, "virtual container close cause")
	}
}
