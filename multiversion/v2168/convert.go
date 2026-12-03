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

package v2168

import (
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"

	"github.com/df-mc/dragonfly/multiversion/v2169"
	"github.com/df-mc/dragonfly/multiversion/v2193"
	"github.com/df-mc/dragonfly/multiversion/v786"
	"github.com/df-mc/dragonfly/multiversion/v800"
)

func FromLatestShared(proto uint32, pk packet.Packet) ([]packet.Packet, bool) {
	if out, ok := convertFromLatest(proto, pk); ok {
		return out, true
	}
	return v2169.FromLatestShared(proto, pk)
}

func ToLatestShared(proto uint32, pk packet.Packet) ([]packet.Packet, bool) {
	if out, ok := convertToLatest(proto, pk); ok {
		return out, true
	}
	return v2169.ToLatestShared(proto, pk)
}

func convertFromLatest(proto uint32, pk packet.Packet) (out []packet.Packet, ok bool) {
	switch pk := pk.(type) {
	case *packet.ItemStackResponse:
		return []packet.Packet{fromLatestItemStackResponse(pk)}, true
	case *packet.StartGame:
		if proto == 2144 {
			out, _ := v2169.FromLatestShared(proto, pk)
			return []packet.Packet{&startGame2144{StartGame: *out[0].(*v2193.StartGame)}}, true
		}
	case *packet.LevelChunk, *packet.MoveActorDelta:
		if proto == 2144 {
			return v786.FromLatestShared(proto, pk)
		}
	case *packet.PlayerList:
		if proto == 2144 {
			return []packet.Packet{v800.FromLatestPlayerList800(pk)}, true
		}
	case *packet.PlayerAuthInput:
		if proto == 2144 {
			return []packet.Packet{&playerAuthInput2144{PlayerAuthInput: *v786.FromLatestPlayerAuthInput(pk)}}, true
		}
	case *packet.ResourcePacksInfo:
		if proto == 2144 {
			return []packet.Packet{&resourcePacksInfo{ResourcePacksInfo: *pk}}, true
		}
	case *packet.SetScore:
		return []packet.Packet{fromLatestSetScore(pk)}, true
	}
	return nil, false
}

func convertToLatest(proto uint32, pk packet.Packet) (out []packet.Packet, ok bool) {
	switch pk := pk.(type) {
	case *ItemStackResponse:
		return []packet.Packet{toLatestItemStackResponse(pk)}, true
	case *startGame2144:
		return []packet.Packet{&pk.StartGame.StartGame}, true
	case *v786.LevelChunk, *v786.MoveActorDelta:
		return v786.ToLatestShared(proto, pk)
	case *v800.PlayerList:
		return []packet.Packet{v800.ToLatestPlayerList800(pk)}, true
	case *playerAuthInput2144:
		return []packet.Packet{v786.ToLatestPlayerAuthInput(&pk.PlayerAuthInput)}, true
	case *resourcePacksInfo:
		return []packet.Packet{&pk.ResourcePacksInfo}, true
	case *SetScore:
		return []packet.Packet{toLatestSetScore(pk)}, true
	}
	return nil, false
}
