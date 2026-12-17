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

package server

import (
	"io"
	"log/slog"
	"testing"

	"github.com/df-mc/dragonfly/server/item/creative"
	"github.com/df-mc/dragonfly/server/item/recipe"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/df-mc/dragonfly/server/world"
)

func TestServerInstancesKeepSeparateSessionsAndSharedCatalogs(t *testing.T) {
	conf := Config{Log: slog.New(slog.NewTextHandler(io.Discard, nil)), DisableResourceBuilding: true,
		Generator: func(world.Dimension) world.Generator { return world.NopGenerator{} }, Chat: chat.New()}
	first := conf.New()
	items, recipes := len(creative.Items()), len(recipe.Recipes())
	first.Listen()
	defer first.Close()
	conf.Chat = chat.New()
	second := conf.New()
	second.Listen()
	defer second.Close()
	if len(creative.Items()) != items || len(recipe.Recipes()) != recipes {
		t.Fatal("creating servers duplicated vanilla catalogs")
	}
	if first.sessions == second.sessions {
		t.Fatal("servers share a session list")
	}
	if first.Chat() == second.Chat() || second.Chat() != conf.Chat {
		t.Fatal("servers did not keep their configured chat")
	}
}
