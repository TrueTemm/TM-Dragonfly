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

package v2169

import (
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type dimensionData struct{ packet.DimensionData }

func (pk *dimensionData) Marshal(io protocol.IO) {
	protocol.FuncSlice(io, &pk.Definitions, func(d *protocol.DimensionDefinition) {
		io.String(&d.Name)
		maximumY := d.MinimumY + d.HeightRange
		io.Varint32(&maximumY)
		io.Varint32(&d.MinimumY)
		d.HeightRange = maximumY - d.MinimumY
		io.Varint32(&d.Generator)
		io.Varint32(&d.DimensionType)
		io.UUID(&d.PackID)
	})
}
