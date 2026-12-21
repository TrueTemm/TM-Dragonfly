package conformance

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"

	"github.com/df-mc/dragonfly/multiversion/blockpalette"
	"github.com/df-mc/dragonfly/multiversion/v786"
	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestFallingBlockVariantWire(t *testing.T) {
	world.DefaultBlockRegistry.Finalize()
	rid := world.DefaultBlockRegistry.BlockRuntimeID(block.Gravel{})
	const variant, name = protocol.EntityDataKeyVariant, protocol.EntityDataKeyName

	for _, p := range protocols() {
		t.Run(fmt.Sprint(p.ID()), func(t *testing.T) {
			want := int32(blockpalette.HashFor(uint32(p.ID()), rid))
			if p.ID() == 786 && want == int32(rid) {
				t.Fatal("gravel must have a different network ID in protocol 786")
			}

			source := &packet.AddActor{EntityType: "minecraft:falling_block",
				EntityMetadata: protocol.EntityMetadata{variant: int32(rid), name: "Gravel"}}
			pool := p.Packets(false)
			out := p.ConvertFromLatest(source, nil)
			if len(out) != 1 || out[0].ID() != packet.IDAddActor {
				t.Fatalf("expected one AddActor, got %v", out)
			}
			buf := new(bytes.Buffer)
			out[0].Marshal(p.NewWriter(buf, 0))

			wire := pool[packet.IDAddActor]()
			wire.Marshal(p.NewReader(buf, 0, true))
			if buf.Len() != 0 {
				t.Fatalf("AddActor leaves %d unread bytes", buf.Len())
			}
			metadata := reflect.ValueOf(wire).Elem().FieldByName("EntityMetadata")
			if !metadata.IsValid() {
				t.Fatalf("wire AddActor %T lacks metadata", wire)
			}
			meta := metadata.Interface().(protocol.EntityMetadata)
			if meta[variant] != want || meta[name] != "Gravel" {
				t.Errorf("wire metadata = %v, want Variant=%d and Name=Gravel", meta, want)
			}
			if source.EntityMetadata[variant] != int32(rid) || source.EntityMetadata[name] != "Gravel" {
				t.Error("outbound conversion mutated source metadata")
			}

			if wire, ok := wire.(*v786.AddActor); ok {
				wire.EntityMetadata[variant] = want
				converted := p.ConvertToLatest(wire, nil)
				if len(converted) != 1 {
					t.Fatalf("decoded AddActor converted to %d packets", len(converted))
				}
				actor, ok := converted[0].(*packet.AddActor)
				if !ok {
					t.Fatalf("decoded AddActor converted to %T", converted[0])
				}
				if actor.EntityMetadata[variant] != int32(rid) || actor.EntityMetadata[name] != "Gravel" {
					t.Errorf("decoded metadata = %v, want Variant=%d and Name=Gravel", actor.EntityMetadata, rid)
				}
				if wire.EntityMetadata[variant] != want || wire.EntityMetadata[name] != "Gravel" {
					t.Error("inbound conversion mutated wire metadata")
				}
			}
		})
	}
}

func TestAddActorOtherVariantsUnchanged(t *testing.T) {
	for _, tt := range []struct {
		entity  string
		variant any
	}{
		{entity: "minecraft:sheep", variant: int32(15)},
		{entity: "minecraft:falling_block", variant: int16(15)},
		{entity: "minecraft:falling_block"},
	} {
		p := v786.Protocol{}
		meta := protocol.EntityMetadata{}
		if tt.variant != nil {
			meta[protocol.EntityDataKeyVariant] = tt.variant
		}
		source := &packet.AddActor{EntityType: tt.entity, EntityMetadata: meta}
		out := p.ConvertFromLatest(source, nil)[0].(*v786.AddActor)
		if got, ok := out.EntityMetadata[protocol.EntityDataKeyVariant]; got != tt.variant || ok != (tt.variant != nil) {
			t.Errorf("%s outbound Variant = %v (present %v), want %v", tt.entity, got, ok, tt.variant)
		}
		in := p.ConvertToLatest(out, nil)[0].(*packet.AddActor)
		if got, ok := in.EntityMetadata[protocol.EntityDataKeyVariant]; got != tt.variant || ok != (tt.variant != nil) {
			t.Errorf("%s inbound Variant = %v (present %v), want %v", tt.entity, got, ok, tt.variant)
		}
	}
}
