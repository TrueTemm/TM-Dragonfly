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
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "unsafe"

	"github.com/df-mc/dragonfly/server/block"
	"github.com/df-mc/dragonfly/server/entity"
	"github.com/df-mc/dragonfly/server/internal/packbuilder"
	"github.com/df-mc/dragonfly/server/internal/packsecure"
	"github.com/df-mc/dragonfly/server/player"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/df-mc/dragonfly/server/player/playerdb"
	"github.com/df-mc/dragonfly/server/session"
	"github.com/df-mc/dragonfly/server/world"
	"github.com/df-mc/dragonfly/server/world/biome"
	"github.com/df-mc/dragonfly/server/world/generator"
	"github.com/df-mc/dragonfly/server/world/mcdb"
	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	"github.com/sandertv/gophertunnel/minecraft/resource"
)

const defaultServerName = "TM-Dragonfly Server"

type Config struct {
	Log *slog.Logger

	Listeners []func(conf Config) (Listener, error)

	Name string

	SubName string

	Resources []*resource.Pack

	ResourcesRequired bool

	DisableResourceBuilding bool

	Allower Allower

	AuthDisabled bool

	MuteEmoteChat bool

	MaxPlayers int

	MaxChunkRadius int

	Difficulty world.Difficulty

	SpawnProtection int

	JoinMessage, QuitMessage, ShutdownMessage chat.Translation

	Chat *chat.Chat

	StatusProvider minecraft.ServerStatusProvider

	Compression packet.Compression

	PlayerProvider player.Provider

	WorldProvider world.Provider

	ReadOnlyWorld bool

	WorldsFolder string

	AlwaysDay bool

	FallDamage bool

	DefaultGameMode world.GameMode

	Generator func(dim world.Dimension) world.Generator

	RandomTickSpeed int

	SaveInterval time.Duration

	ChunkUnloadInterval time.Duration

	ChunkLoadWorkers int

	Entities world.EntityRegistry

	Blocks world.BlockRegistry
}

func (conf Config) New() *Server {
	if conf.Log == nil {
		conf.Log = slog.Default()
	}
	if len(conf.Listeners) == 0 {
		conf.Log.Warn("config: no listeners set, no connections will be accepted")
	}
	if conf.Name == "" {
		conf.Name = defaultServerName
	}
	conf.SubName = srvSub()
	conf.StatusProvider = statusProvider{name: conf.Name, subName: conf.SubName}
	if conf.PlayerProvider == nil {
		conf.PlayerProvider = player.NopProvider{}
	}
	if conf.Allower == nil {
		conf.Allower = allower{}
	}
	if conf.WorldProvider == nil {
		conf.WorldProvider = world.NopProvider{}
	}
	if conf.Generator == nil {
		conf.Generator = loadGenerator
	}
	if conf.MaxChunkRadius == 0 {
		conf.MaxChunkRadius = 12
	}
	if conf.ShutdownMessage.Zero() {
		conf.ShutdownMessage = chat.MessageServerDisconnect
	}
	if conf.Chat == nil {
		conf.Chat = chat.Global
	}
	if len(conf.Entities.Types()) == 0 {
		conf.Entities = entity.DefaultRegistry
	}
	if conf.Blocks == nil {
		conf.Blocks = world.DefaultBlockRegistry
	}
	if conf.Compression == nil {
		conf.Compression = packet.SnappyCompression
	}

	conf.Blocks.Finalize()
	world.DefaultBlockRegistry.Finalize()

	if !conf.DisableResourceBuilding {
		if pack, ok := packbuilder.BuildResourcePack(conf.Blocks); ok {
			conf.Resources = append(conf.Resources, pack)
		}
	}

	conf.Resources = slices.Clone(conf.Resources)

	srv := &Server{
		conf:     conf,
		sessions: session.NewList(),
		incoming: make(chan incoming),
		p:        make(map[uuid.UUID]*onlinePlayer),
		world:    &world.World{},
	}
	for _, lf := range conf.Listeners {
		l, err := lf(conf)
		if err != nil {
			conf.Log.Error("create listener: " + err.Error())
			continue
		}
		srv.listeners = append(srv.listeners, l)
	}

	registerVanillaCatalogs()

	srv.world = srv.newWorld(conf.WorldProvider, MainWorldName, conf.Generator(world.Overworld), false)
	srv.wm.worlds = map[string]*world.World{MainWorldName: srv.world}
	srv.conf.Log.Info("Opened world.", "name", srv.world.Name())
	if conf.Difficulty != nil {
		srv.world.SetDifficulty(conf.Difficulty)
	}

	return srv
}

type UserConfig struct {
	Network struct {
		Address        string
		EnablePreviews bool
		NetherNet      struct {
			Enabled     bool
			Certificate string
			PrivateKey  string
			ICEAddress  string
			PublicIP    string
			SharedUDP   bool
		}
	}
	Server struct {
		Name string

		AuthEnabled bool

		DisableJoinQuitMessages bool

		MuteEmoteChat bool
	}
	World struct {
		SaveData bool

		Folder string

		WorldsFolder string

		AlwaysDay bool

		FallDamage bool

		DefaultGameMode string

		RandomTickSpeed int

		Generator string

		Difficulty string

		SpawnProtection int
	}
	Players struct {
		MaxCount int

		MaximumChunkRadius int

		SaveData bool

		Folder string
	}
	Debug struct {
		PprofAddress string
	}
	Resources struct {
		AutoBuildPack bool

		Folder string

		Required bool

		EncryptPacks bool // false serves resources/ as-is, no .secured copies
	}
}

func (uc UserConfig) Config(log *slog.Logger) (conf Config, err error) {
	if _, ok := difficultyByName(uc.World.Difficulty); !ok {
		return Config{}, fmt.Errorf("config: unknown Difficulty %q (peaceful, easy, normal or hard)", uc.World.Difficulty)
	}
	switch uc.World.Generator {
	case "", "flat", "current", "loaded":
	default:
		return Config{}, fmt.Errorf("config: unknown Generator %q (flat or current)", uc.World.Generator)
	}
	conf = Config{
		Log:                     log,
		Name:                    uc.Server.Name,
		ResourcesRequired:       uc.Resources.Required,
		AuthDisabled:            !uc.Server.AuthEnabled,
		MuteEmoteChat:           uc.Server.MuteEmoteChat,
		MaxPlayers:              uc.Players.MaxCount,
		MaxChunkRadius:          uc.Players.MaximumChunkRadius,
		DisableResourceBuilding: !uc.Resources.AutoBuildPack,
		RandomTickSpeed:         uc.World.RandomTickSpeed,
		AlwaysDay:               uc.World.AlwaysDay,
		FallDamage:              uc.World.FallDamage,
	}
	if uc.World.DefaultGameMode != "" {
		mode, ok := gameModeByName(uc.World.DefaultGameMode)
		if !ok {
			return conf, fmt.Errorf("config: unknown DefaultGameMode %q (survival, creative, adventure or spectator)", uc.World.DefaultGameMode)
		}
		conf.DefaultGameMode = mode
	}
	if uc.World.SaveData {
		conf.WorldsFolder = uc.World.WorldsFolder
		if conf.WorldsFolder != "" {

			if err = os.MkdirAll(conf.WorldsFolder, 0777); err != nil {
				return conf, fmt.Errorf("create worlds folder: %w", err)
			}
		}
	}
	if conf.RandomTickSpeed <= 0 {

		conf.RandomTickSpeed = -1
	}
	if !uc.Server.DisableJoinQuitMessages {
		conf.JoinMessage, conf.QuitMessage = chat.MessageJoin, chat.MessageQuit
	}
	if uc.World.SaveData {
		provider, openErr := (mcdb.Config{Log: log}).Open(uc.World.Folder)
		if openErr != nil {
			return conf, fmt.Errorf("create world provider: %w", openErr)
		}
		conf.WorldProvider = provider
		defer func() {
			if err != nil {
				err = errors.Join(err, provider.Close())
				conf.WorldProvider = nil
			}
		}()
	}
	conf.Resources, err = loadResources(uc.Resources.Folder, uc.Resources.EncryptPacks)
	if err != nil {
		return conf, fmt.Errorf("load resources: %w", err)
	}

	folder, _ := filepath.Abs(uc.Resources.Folder)
	for i, pack := range conf.Resources {
		log.Info("Loaded resource pack.", "order", i+1, "name", pack.Name(), "uuid", pack.UUID().String(), "version", pack.Version(), "size", pack.Len(), "folder", folder)
	}
	if len(conf.Resources) == 0 {
		log.Info("No resource packs found.", "folder", uc.Resources.Folder)
	}
	if uc.Players.SaveData {
		conf.PlayerProvider, err = playerdb.NewProvider(uc.Players.Folder)
		if err != nil {
			return conf, fmt.Errorf("create player provider: %w", err)
		}
	}
	conf.Generator = worldGenerator(uc.World.Generator)
	if conf.MaxChunkRadius > maxRenderChunks {
		conf.MaxChunkRadius = maxRenderChunks // render distance safety cap
	}
	if d, ok := difficultyByName(uc.World.Difficulty); ok {
		conf.Difficulty = d
	}
	conf.SpawnProtection = uc.World.SpawnProtection
	if uc.Network.NetherNet.Enabled && uc.Network.NetherNet.SharedUDP {
		shared := &sharedGameUDP{address: uc.Network.Address}
		conf.Listeners = append(conf.Listeners, func(c Config) (Listener, error) {
			return uc.sharedRakNetListener(c, shared)
		})
		conf.Listeners = append(conf.Listeners, func(c Config) (Listener, error) {
			return uc.netherNetListenerWithUDP(c, shared)
		})
	} else {
		conf.Listeners = append(conf.Listeners, uc.listenerFunc)
		if uc.Network.NetherNet.Enabled {
			conf.Listeners = append(conf.Listeners, uc.netherNetListener)
		}
	}
	return conf, nil
}

func difficultyByName(name string) (world.Difficulty, bool) {
	switch name {
	case "peaceful", "0":
		return world.DifficultyPeaceful, true
	case "easy", "1":
		return world.DifficultyEasy, true
	case "normal", "2", "":
		return world.DifficultyNormal, true
	case "hard", "3":
		return world.DifficultyHard, true
	}
	return nil, false
}

const maxRenderChunks = 16

func worldGenerator(mode string) func(world.Dimension) world.Generator {
	if mode == "current" || mode == "loaded" {
		return func(world.Dimension) world.Generator { return world.NopGenerator{} } // loaded world as-is
	}
	return loadGenerator
}

func loadResources(dir string, encrypt bool) ([]*resource.Pack, error) {
	load := packsecure.LoadPlain
	if encrypt {
		load = packsecure.Load
	}
	packs, err := load(dir)
	if err != nil {
		return nil, err
	}
	return newestOfEach(packs), nil
}

func newestOfEach(packs []*resource.Pack) []*resource.Pack {
	newest := make(map[string]*resource.Pack)
	var order []string
	for _, p := range packs {
		id := p.UUID().String()
		current, seen := newest[id]
		if !seen {
			order = append(order, id)
		}
		if !seen || newerVersion(p.Version(), current.Version()) {
			newest[id] = p
		}
	}
	kept := make([]*resource.Pack, 0, len(order))
	for _, id := range order {
		kept = append(kept, newest[id])
	}
	if len(kept) != len(packs) {
		for _, p := range packs {
			if newest[p.UUID().String()] != p {
				slog.Warn("An older version of a resource pack is ignored: delete it.", "name", p.Name(), "uuid", p.UUID().String(), "version", p.Version())
			}
		}
	}
	return kept
}

func newerVersion(a, b string) bool {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		x, _ := strconv.Atoi(as[i])
		y, _ := strconv.Atoi(bs[i])
		if x != y {
			return x > y
		}
	}
	return len(as) > len(bs)
}

func loadGenerator(world.Dimension) world.Generator {
	return generator.NewFlat(biome.Plains{}, []world.Block{block.Grass{}, block.Dirt{}, block.Dirt{}, block.Bedrock{}})
}

func gameModeByName(name string) (world.GameMode, bool) {
	switch strings.ToLower(name) {
	case "survival", "s", "0":
		return world.GameModeSurvival, true
	case "creative", "c", "1":
		return world.GameModeCreative, true
	case "adventure", "a", "2":
		return world.GameModeAdventure, true
	case "spectator", "sp", "3":
		return world.GameModeSpectator, true
	}
	return nil, false
}

func DefaultConfig() UserConfig {
	c := UserConfig{}
	c.Network.Address = ":19132"
	c.Network.NetherNet.Enabled = true
	c.Network.NetherNet.SharedUDP = true
	c.Server.Name = defaultServerName
	c.Server.AuthEnabled = true
	c.World.SaveData = true
	c.World.Folder = "worlds/world"
	c.World.WorldsFolder = "worlds"
	c.World.AlwaysDay = true
	c.World.FallDamage = true
	c.World.DefaultGameMode = "survival"
	c.World.RandomTickSpeed = 0
	c.World.Generator = "flat" // "flat" or "current" for the loaded world untouched
	c.World.Difficulty = "normal"
	c.World.SpawnProtection = 16

	c.Players.MaximumChunkRadius = 10
	c.Players.SaveData = true
	c.Players.Folder = "players"
	c.Resources.AutoBuildPack = true
	c.Resources.Folder = "resources"
	c.Resources.Required = false
	c.Resources.EncryptPacks = true
	return c
}

//go:linkname creative_registerCreativeItems github.com/df-mc/dragonfly/server/item/creative.registerCreativeItems
func creative_registerCreativeItems()

//go:linkname recipe_registerVanilla github.com/df-mc/dragonfly/server/item/recipe.registerVanilla
func recipe_registerVanilla()

var registerVanillaCatalogs = sync.OnceFunc(func() {
	creative_registerCreativeItems()
	recipe_registerVanilla()
})
