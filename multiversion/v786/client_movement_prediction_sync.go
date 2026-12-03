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

package v786

import (
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

const movementPredictionFlags = 123

type ClientMovementPredictionSync struct {
	ActorFlags protocol.Bitset

	BoundingBoxScale float32

	BoundingBoxWidth float32

	BoundingBoxHeight float32

	MovementSpeed float32

	UnderwaterMovementSpeed float32

	LavaMovementSpeed float32

	JumpStrength float32

	Health float32

	Hunger float32

	EntityUniqueID int64

	Flying bool
}

func (*ClientMovementPredictionSync) ID() uint32 {
	return IDClientMovementPredictionSync
}

func (pk *ClientMovementPredictionSync) Marshal(io protocol.IO) {
	io.Bitset(&pk.ActorFlags, movementPredictionFlags)
	io.Float32(&pk.BoundingBoxScale)
	io.Float32(&pk.BoundingBoxWidth)
	io.Float32(&pk.BoundingBoxHeight)
	io.Float32(&pk.MovementSpeed)
	io.Float32(&pk.UnderwaterMovementSpeed)
	io.Float32(&pk.LavaMovementSpeed)
	io.Float32(&pk.JumpStrength)
	io.Float32(&pk.Health)
	io.Float32(&pk.Hunger)
	io.Varint64(&pk.EntityUniqueID)
	if ProtoOf(io) != 785 {
		io.Bool(&pk.Flying)
	}
}

func ResizeActorFlags(flags protocol.Bitset, size int) protocol.Bitset {
	result := protocol.NewBitset(size)
	for i := 0; i < min(flags.Len(), size); i++ {
		if flags.Load(i) {
			result.Set(i)
		}
	}
	return result
}
