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
	"github.com/df-mc/dragonfly/server/world/mcdb"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInvalidWorldSettingsFailBeforeOpeningWorld(t *testing.T) {
	for _, field := range []string{"Difficulty", "Generator"} {
		t.Run(field, func(t *testing.T) {
			uc := DefaultConfig()
			root := t.TempDir()
			uc.World.WorldsFolder = filepath.Join(root, "worlds")
			uc.World.Folder = filepath.Join(uc.World.WorldsFolder, "world")
			if field == "Difficulty" {
				uc.World.Difficulty = "normla"
			} else {
				uc.World.Generator = "curent"
			}
			_, err := uc.Config(slog.New(slog.NewTextHandler(io.Discard, nil)))
			if err == nil || !strings.Contains(err.Error(), field) {
				t.Fatalf("invalid %s returned %v", field, err)
			}
			if _, err := os.Stat(uc.World.WorldsFolder); !os.IsNotExist(err) {
				t.Fatalf("world folder touched: %v", err)
			}
		})
	}
}

func TestWorldConfigKeepsExistingGeneratorNames(t *testing.T) {
	for _, generator := range []string{"", "flat", "current", "loaded"} {
		uc := DefaultConfig()
		uc.World.SaveData, uc.Players.SaveData = false, false
		uc.World.Generator = generator
		uc.Resources.Folder = t.TempDir()
		conf, err := uc.Config(slog.New(slog.NewTextHandler(io.Discard, nil)))
		if err != nil || conf.Generator == nil || conf.Difficulty == nil {
			t.Fatalf("generator %q returned %v", generator, err)
		}
	}
}

func TestConfigFailureReleasesWorldDatabase(t *testing.T) {
	for _, stage := range []string{"resources", "players"} {
		t.Run(stage, func(t *testing.T) {
			root := t.TempDir()
			uc := DefaultConfig()
			uc.World.WorldsFolder = filepath.Join(root, "worlds")
			uc.World.Folder = filepath.Join(uc.World.WorldsFolder, "world")
			uc.Resources.Folder = filepath.Join(root, "resources")
			if err := os.Mkdir(uc.Resources.Folder, 0755); err != nil {
				t.Fatal(err)
			}
			uc.Resources.EncryptPacks = false
			uc.Players.Folder = filepath.Join(root, "players")
			blocked := filepath.Join(root, "blocked")
			if err := os.WriteFile(blocked, []byte("not a directory"), 0644); err != nil {
				t.Fatal(err)
			}
			if stage == "resources" {
				uc.Resources.Folder = blocked
			} else {
				uc.Players.Folder = blocked
			}
			conf, err := uc.Config(slog.New(slog.NewTextHandler(io.Discard, nil)))
			if err == nil || !strings.Contains(err.Error(), map[string]string{"resources": "load resources", "players": "create player provider"}[stage]) {
				t.Fatalf("expected %s error, got %v", stage, err)
			}
			if conf.WorldProvider != nil {
				t.Fatal("failed config retained a closed world provider")
			}
			db, err := mcdb.Open(uc.World.Folder)
			if err != nil {
				t.Fatalf("world database remains locked: %v", err)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
