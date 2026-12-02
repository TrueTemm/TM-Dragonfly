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

package v2193

import (
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type Preview2192 struct{ Protocol }

func (Preview2192) ID() int32 { return 2192 }

func (Preview2192) Ver() string { return "1.26.50.26" }

func (p Preview2192) Packets(listener bool) packet.Pool {
	pool := p.Protocol.Packets(listener)
	if !listener {
		pool[packet.IDSetScore] = func() packet.Packet { return &setScore2192{} }
	}
	return pool
}

func (p Preview2192) ConvertToLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	if score, ok := pk.(*setScore2192); ok {
		return []packet.Packet{&score.SetScore}
	}
	return p.Protocol.ConvertToLatest(pk, conn)
}

func (p Preview2192) ConvertFromLatest(pk packet.Packet, conn *minecraft.Conn) []packet.Packet {
	out := p.Protocol.ConvertFromLatest(pk, conn)
	switch pk := out[0].(type) {
	case *StartGame:
		pk.BaseGameVersion, pk.GameVersion = p.Ver(), p.Ver()
	case *packet.SetScore:
		return []packet.Packet{&setScore2192{SetScore: *pk}}
	}
	return out
}

type setScore2192 struct{ packet.SetScore }

func (pk *setScore2192) Marshal(io protocol.IO) {
	protocol.FuncIOSlice(io, &pk.Entries, score2192)
}

func score2192(io protocol.IO, entry *protocol.ScoreboardEntry) {
	variant := uint32(entry.IdentityType)
	io.Varuint32(&variant)
	if variant > protocol.ScoreboardIdentityFakePlayer {
		io.UnknownEnumOption(variant, "scoreboard entry")
		return
	}
	entry.IdentityType = uint8(variant)
	names := [...]string{"remove", "changeplayer", "changeentity", "changefakeplayer"}
	name := names[variant]
	io.String(&name)
	io.Varint64(&entry.EntryID)
	switch entry.IdentityType {
	case protocol.ScoreboardIdentityRemove:
		var objective protocol.Optional[protocol.Optional[string]]
		if entry.ObjectiveName != "" {
			objective = protocol.Option(protocol.Option(entry.ObjectiveName))
		}
		protocol.OptionalFunc(io, &objective, func(inner *protocol.Optional[string]) {
			protocol.OptionalFunc(io, inner, io.String)
		})
		inner, _ := objective.Value()
		entry.ObjectiveName, _ = inner.Value()
	case protocol.ScoreboardIdentityEntity, protocol.ScoreboardIdentityPlayer:
		io.String(&entry.ObjectiveName)
		io.Int32(&entry.Score)
		io.ActorUniqueID(&entry.EntityUniqueID)
	case protocol.ScoreboardIdentityFakePlayer:
		io.String(&entry.ObjectiveName)
		io.Int32(&entry.Score)
		io.String(&entry.DisplayName)
	}
}
