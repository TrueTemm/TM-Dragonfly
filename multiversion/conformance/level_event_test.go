package conformance

import (
	"fmt"
	"testing"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestLevelEventConversionDoesNotMutateSharedPacket(t *testing.T) {
	finaliseOnce.Do(world.DefaultBlockRegistry.Finalize)
	rid := world.DefaultBlockRegistry.BlockRuntimeID(block.Sand{})
	versions := protocols()
	for _, event := range []int32{packet.LevelEventParticlesDestroyBlock, packet.LevelEventParticlesCrackBlock} {
		for _, reverse := range []bool{false, true} {
			source := packet.LevelEvent{EventType: event, EventData: int32(rid)}
			original := source
			for i := range versions {
				index := i
				if reverse {
					index = len(versions) - 1 - i
				}
				p := versions[index]
				t.Run(fmt.Sprintf("%d/%d/%t", event, p.ID(), reverse), func(t *testing.T) {
					fresh := original
					wantPackets := p.ConvertFromLatest(&fresh, nil)
					gotPackets := p.ConvertFromLatest(&source, nil)
					if len(wantPackets) != 1 || len(gotPackets) != 1 {
						t.Fatal("expected one level event")
					}
					want := wantPackets[0].(*packet.LevelEvent)
					got := gotPackets[0].(*packet.LevelEvent)
					if *got != *want {
						t.Fatalf("shared event = %+v, fresh event = %+v", got, want)
					}
					if source != original {
						t.Fatalf("source changed from %+v to %+v", original, source)
					}
				})
			}
		}
	}
}
