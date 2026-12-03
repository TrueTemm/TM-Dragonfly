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
	"github.com/df-mc/dragonfly/multiversion/v2193"
	"github.com/df-mc/dragonfly/multiversion/v786"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

type startGame2144 struct{ v2193.StartGame }

func (pk *startGame2144) Marshal(io protocol.IO) {
	wire := startGameIO{IO: io}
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

type startGameIO struct{ protocol.IO }

func (io startGameIO) GameRule(rule *protocol.GameRule) {
	v786.GameRuleLegacy(io, rule)
}
