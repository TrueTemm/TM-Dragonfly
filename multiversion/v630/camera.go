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

package v630

import (
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type cameraPresets609 struct{ packet.CameraPresets }

func (pk *cameraPresets609) Marshal(io protocol.IO) {
	protocol.FuncSlice(io, &pk.Presets, func(preset *protocol.CameraPreset) {
		io.String(&preset.Name)
		io.String(&preset.Parent)
		protocol.OptionalFunc(io, &preset.PosX, io.Float32)
		protocol.OptionalFunc(io, &preset.PosY, io.Float32)
		protocol.OptionalFunc(io, &preset.PosZ, io.Float32)
		protocol.OptionalFunc(io, &preset.RotX, io.Float32)
		protocol.OptionalFunc(io, &preset.RotY, io.Float32)
		protocol.OptionalFunc(io, &preset.AudioListener, io.Uint8)
		protocol.OptionalFunc(io, &preset.PlayerEffects, io.Bool)
	})
}

type cameraInstruction609 struct{ packet.CameraInstruction }

func (pk *cameraInstruction609) Marshal(io protocol.IO) {
	protocol.OptionalFunc(io, &pk.Set, func(set *protocol.CameraInstructionSet) {
		io.Uint32(&set.Preset)
		protocol.OptionalMarshaler(io, &set.Ease)
		protocol.OptionalFunc(io, &set.Position, io.Vec3)
		protocol.OptionalFunc(io, &set.Rotation, io.Vec2)
		protocol.OptionalFunc(io, &set.Facing, io.Vec3)
		protocol.OptionalFunc(io, &set.Default, io.Bool)
	})
	protocol.OptionalFunc(io, &pk.Clear, io.Bool)
	protocol.OptionalMarshaler(io, &pk.Fade)
}
