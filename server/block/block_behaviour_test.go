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

package block_test

import (
	"context"
	"testing"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/block/cube"
	"github.com/df-mc/dragonfly/server/entity"
	"github.com/df-mc/dragonfly/server/world"
)

func TestTorchBreaksWithoutSupport(t *testing.T) {
	w := world.Config{Synchronous: true, Entities: entity.DefaultRegistry}.New()
	defer w.Close()

	support, torch := cube.Pos{0, 0, 0}, cube.Pos{0, 1, 0}
	w.Do(func(tx *world.Tx) {
		tx.SetBlock(support, block.Stone{}, nil)
		tx.SetBlock(torch, block.Torch{Facing: cube.FaceDown}, nil)
		tx.SetBlock(support, block.Air{}, nil)
	})
	w.AdvanceTick()

	b, err := world.Call(context.Background(), w, func(tx *world.Tx) (world.Block, error) {
		return tx.Block(torch), nil
	})
	if err != nil {
		t.Fatalf("read torch block: %v", err)
	}
	if b != (block.Air{}) {
		t.Errorf("expected torch to break after removing its support, got %v", b)
	}
}

func TestBedSafeSpawnChecksCollisionAndSupport(t *testing.T) {
	foot := cube.Pos{0, 4, 0}
	head := foot.Side(cube.FaceNorth)
	first := foot.Side(cube.FaceWest)
	second := first.Side(cube.FaceSouth)
	for _, test := range []struct {
		name                 string
		feet, ceiling, floor world.Block
		want                 cube.Pos
	}{
		{name: "clear", want: first},
		{name: "low ceiling", ceiling: block.Stone{}, want: second},
		{name: "glass in feet", feet: block.Glass{}, want: second},
		{name: "top slab in ceiling", ceiling: block.Slab{Block: block.Stone{}, Top: true}, want: second},
		{name: "ladder clear of hitbox", ceiling: block.Ladder{Facing: cube.North}, want: first},
		{name: "fence protruding from floor", floor: block.WoodFence{Wood: block.OakWood()}, want: second},
		{name: "lower slab as floor", floor: block.Slab{Block: block.Stone{}}, want: first},
		{name: "missing floor", floor: block.Air{}, want: second},
	} {
		t.Run(test.name, func(t *testing.T) {
			w := world.Config{Synchronous: true, Entities: entity.DefaultRegistry}.New()
			defer w.Close()
			type spawn struct {
				pos cube.Pos
				ok  bool
			}
			got, err := world.Call(context.Background(), w, func(tx *world.Tx) (spawn, error) {
				for _, pos := range []cube.Pos{foot, head, first, second} {
					tx.SetBlock(pos.Side(cube.FaceDown), block.Stone{}, nil)
				}
				bed := block.Bed{Facing: cube.North}
				tx.SetBlock(foot, bed, nil)
				bed.Head = true
				tx.SetBlock(head, bed, nil)
				if test.feet != nil {
					tx.SetBlock(first, test.feet, nil)
				}
				if test.ceiling != nil {
					tx.SetBlock(first.Side(cube.FaceUp), test.ceiling, nil)
				}
				if test.floor != nil {
					tx.SetBlock(first.Side(cube.FaceDown), test.floor, nil)
				}
				pos, ok := bed.SafeSpawn(head, tx)
				return spawn{pos, ok}, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if !got.ok || got.pos != test.want {
				t.Fatalf("SafeSpawn = %v, %t; want %v, true", got.pos, got.ok, test.want)
			}
		})
	}
}
