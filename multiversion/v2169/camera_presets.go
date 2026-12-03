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

type cameraPresets struct{ packet.CameraPresets }

func (pk *cameraPresets) Marshal(io protocol.IO) {
	protocol.FuncSlice(io, &pk.Presets, func(p *protocol.CameraPreset) {
		io.String(&p.Name)
		io.String(&p.Parent)
		protocol.OptionalFunc(io, &p.PosX, io.Float32)
		protocol.OptionalFunc(io, &p.PosY, io.Float32)
		protocol.OptionalFunc(io, &p.PosZ, io.Float32)
		protocol.OptionalFunc(io, &p.RotX, io.Float32)
		protocol.OptionalFunc(io, &p.RotY, io.Float32)
		protocol.OptionalFunc(io, &p.RotationSpeed, io.Float32)
		protocol.OptionalFunc(io, &p.SnapToTarget, io.Bool)
		protocol.OptionalFunc(io, &p.HorizontalRotationLimit, io.Vec2)
		protocol.OptionalFunc(io, &p.VerticalRotationLimit, io.Vec2)
		protocol.OptionalFunc(io, &p.ContinueTargeting, io.Bool)
		protocol.OptionalFunc(io, &p.TrackingRadius, io.Float32)
		protocol.OptionalFunc(io, &p.ViewOffset, io.Vec2)
		protocol.OptionalFunc(io, &p.EntityOffset, io.Vec3)
		protocol.OptionalFunc(io, &p.Radius, io.Float32)
		protocol.OptionalFunc(io, &p.MinYawLimit, io.Float32)
		protocol.OptionalFunc(io, &p.MaxYawLimit, io.Float32)
		protocol.OptionalFunc(io, &p.AudioListener, io.Uint8)
		protocol.OptionalFunc(io, &p.PlayerEffects, io.Bool)
		protocol.OptionalMarshaler(io, &p.AimAssist)
		protocol.OptionalFunc(io, &p.ControlScheme, io.Uint8)
	})
}
