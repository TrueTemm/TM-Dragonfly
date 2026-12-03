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

type EntityDiagnosticTimingInfo struct {
	protocol.EntityDiagnosticTimingInfo
	withLocation bool
}

func (x *EntityDiagnosticTimingInfo) Marshal(r protocol.IO) {
	r.String(&x.DisplayName)
	r.String(&x.Entity)
	r.Uint64(&x.DurationNanos)
	r.Uint8(&x.PercentOfTotal)
	if x.withLocation {
		position, _ := x.Position.Value()
		dimension, _ := x.Dimension.Value()
		r.Vec3(&position)
		r.String(&dimension)
		x.Position, x.Dimension = protocol.Option(position), protocol.Option(dimension)
	}
}

type ServerBoundDiagnostics struct {
	packet.ServerBoundDiagnostics
	withEntityLocation bool
}

func (pk *ServerBoundDiagnostics) Marshal(io protocol.IO) {
	io.Float32(&pk.AverageFramesPerSecond)
	io.Float32(&pk.AverageServerSimTickTime)
	io.Float32(&pk.AverageClientSimTickTime)
	io.Float32(&pk.AverageBeginFrameTime)
	io.Float32(&pk.AverageInputTime)
	io.Float32(&pk.AverageRenderTime)
	io.Float32(&pk.AverageEndFrameTime)
	io.Float32(&pk.AverageRemainderTimePercent)
	io.Float32(&pk.AverageUnaccountedTimePercent)
	protocol.Slice(io, &pk.MemoryCategoryValues)
	protocol.FuncSlice(io, &pk.EntityDiagnostics, func(entity *protocol.EntityDiagnosticTimingInfo) {
		entry := EntityDiagnosticTimingInfo{EntityDiagnosticTimingInfo: *entity, withLocation: pk.withEntityLocation}
		entry.Marshal(io)
		*entity = entry.EntityDiagnosticTimingInfo
	})
	protocol.Slice(io, &pk.SystemDiagnostics)
	cats, _ := pk.SystemCategories.Value()
	protocol.Slice(io, &cats)
	pk.SystemCategories = protocol.Option(cats)
	protocol.Slice(io, &pk.WhiskerScopes)
}

func toLatestServerBoundDiagnostics(pk *ServerBoundDiagnostics) *packet.ServerBoundDiagnostics {
	out := pk.ServerBoundDiagnostics
	return &out
}
