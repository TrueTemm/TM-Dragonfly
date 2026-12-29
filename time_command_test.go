package main

import (
	"testing"

	"github.com/df-mc/dragonfly/server/cmd"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/go-gl/mathgl/mgl64"
)

type timeCommandSource struct{ output *cmd.Output }

func (*timeCommandSource) Position() mgl64.Vec3                   { return mgl64.Vec3{} }
func (s *timeCommandSource) SendCommandOutput(output *cmd.Output) { s.output = output }

func TestTimeCommandSetArguments(t *testing.T) {
	w := world.Config{Synchronous: true}.New()
	defer w.Close()
	command := cmd.New("time", "set time", nil, timeCmd{})
	for _, test := range []struct {
		input string
		ticks int
	}{
		{"set day", 1000}, {"set midnight", 18000}, {"set 6000", 6000}, {"noon", 6000},
	} {
		t.Run(test.input, func(t *testing.T) {
			source := &timeCommandSource{}
			<-w.Do(func(tx *world.Tx) { command.Execute(test.input, source, tx) }).Done()
			if source.output == nil || source.output.ErrorCount() != 0 {
				t.Fatalf("command failed: %v", source.output)
			}
			if got := w.Time(); got != test.ticks {
				t.Fatalf("time = %d, want %d", got, test.ticks)
			}
		})
	}
	for _, input := range []string{"set", "set day extra", "set nope"} {
		source := &timeCommandSource{}
		before := w.Time()
		<-w.Do(func(tx *world.Tx) { command.Execute(input, source, tx) }).Done()
		if source.output == nil || source.output.ErrorCount() == 0 {
			t.Fatalf("accepted %q", input)
		}
		if w.Time() != before {
			t.Fatalf("invalid input changed time: %q", input)
		}
	}
}
