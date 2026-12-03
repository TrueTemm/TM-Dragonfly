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
	"github.com/df-mc/dragonfly/multiversion/v2169"
	"github.com/df-mc/dragonfly/multiversion/v786"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

type playerAuthInput2144 struct{ v786.PlayerAuthInput }

func (pk *playerAuthInput2144) Marshal(io protocol.IO) {
	switch io := io.(type) {
	case v2169.Reader2169:
		pk.PlayerAuthInput.Marshal(v786.Reader786{Reader: io.Reader, Proto: io.Proto})
	case v2169.Writer2169:
		pk.PlayerAuthInput.Marshal(v786.Writer786{Writer: io.Writer, Proto: io.Proto})
	default:
		pk.PlayerAuthInput.Marshal(io)
	}
}
