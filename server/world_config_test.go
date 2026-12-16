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
