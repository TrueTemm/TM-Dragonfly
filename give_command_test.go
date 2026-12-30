package main

import (
	"testing"

	"github.com/df-mc/dragonfly/server/cmd"
	"github.com/go-gl/mathgl/mgl64"
)

type giveCommandSource struct{ output *cmd.Output }

func (*giveCommandSource) Position() mgl64.Vec3                   { return mgl64.Vec3{} }
func (s *giveCommandSource) SendCommandOutput(output *cmd.Output) { s.output = output }

func TestGiveCommandRejectsNonPositiveCounts(t *testing.T) {
	command := cmd.New("give", "give an item", nil, giveCmd{})
	for _, input := range []string{"stone 0", "stone -1", "stone -64"} {
		t.Run(input, func(t *testing.T) {
			source := &giveCommandSource{}
			command.Execute(input, source, nil)
			if source.output == nil || source.output.ErrorCount() != 1 {
				t.Fatalf("expected one error, got %v", source.output)
			}
			if got := source.output.Errors()[0].Error(); got != "count must be positive" {
				t.Fatalf("error = %q", got)
			}
			if source.output.MessageCount() != 0 {
				t.Fatal("invalid count produced a success message")
			}
		})
	}
}
