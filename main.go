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

package main

import (
	"bufio"
	"fmt"
	"log/slog"
	"net/http"
	_ "net/http/pprof"
	"os"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/df-mc/dragonfly/server"
	"github.com/df-mc/dragonfly/server/player/chat"
	"github.com/pelletier/go-toml"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
)

const bedrockRange = "1.20.0 … 1.26.70"

func main() {
	level := slog.LevelInfo
	if os.Getenv("TMDRAGONFLY_DEBUG") != "" {
		level = slog.LevelDebug
	}
	log := colourLogger(os.Stdout, level)
	slog.SetDefault(log)
	printStartupBanner()

	debug.SetGCPercent(50)
	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(1 << 30)
	}

	log.Info(cBold+cLime+"TM-Dragonfly"+cReset+" starting…", "build", buildStamp())
	chat.Global.Subscribe(chat.StdoutSubscriber{})
	operators, err := loadOps("ops.yml")
	if err != nil {
		log.Error("read operators", "error", err)
		os.Exit(1)
	}
	uc, conf, err := readConfig(log)
	if err != nil {
		log.Error("read config", "error", err)
		os.Exit(1)
	}
	if addr := uc.Debug.PprofAddress; addr != "" {
		go func() {
			log.Info("pprof listening", "addr", addr)
			if err := http.ListenAndServe(addr, nil); err != nil {
				log.Error("pprof: " + err.Error())
			}
		}()
	}

	srv := conf.New()
	srv.CloseOnProgramEnd()
	registerCommands(srv, operators)
	startConsoleReader(log, srv, operators, time.Now())

	srv.Listen()
	log.Info(cLime + "Server is up — Bedrock " + bedrockRange + cReset)
	log.Info(cGray + "Type 'help' for the console commands." + cReset)
	spawn := srv.World().Spawn()
	for p := range srv.Accept() {
		log.Info("Player joined", "name", p.Name(), "version", p.GameVersion())
		p.Handle(spawnProtect{o: operators, name: p.Name(), spawn: spawn, radius: conf.SpawnProtection}) // spawn protection for non-ops
	}
}

func startConsoleReader(log *slog.Logger, srv *server.Server, operators *ops, startedAt time.Time) {
	go func() {
		sc := bufio.NewScanner(os.Stdin)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			switch {
			case line == "help":
				printHelp()
			case strings.HasPrefix(line, "say "):
				if msg := strings.TrimSpace(line[4:]); msg != "" {
					_, _ = chat.Global.WriteString("§a[Server] §r" + msg + "§r")
				}
			case line == "list":
				printList(srv)
			case line == "status":
				printStatus(srv, startedAt)
			case line == "version":
				printVersion()
			case line == "about":
				printAbout()
			case strings.HasPrefix(line, "weather "):
				setWeather(srv, strings.TrimSpace(line[len("weather "):]))
			case strings.HasPrefix(line, "time "):
				setTime(srv, strings.TrimSpace(line[len("time "):]))
			case strings.HasPrefix(line, "op "):
				if nick := strings.TrimSpace(line[3:]); nick != "" {
					display, err := grantOp(srv, operators, nil, nick)
					if err != nil {
						log.Error("save operators", "error", err)
						continue
					}
					fmt.Println(display, "is now an operator")
				}
			case strings.HasPrefix(line, "deop "):
				if nick := strings.TrimSpace(line[5:]); nick != "" {
					if err := operators.remove(nick); err != nil {
						log.Error("save operators", "error", err)
						continue
					}
					fmt.Println(nick, "is no longer an operator")
				}
			case line == "stop":
				log.Info("Stopping the server.")
				if err := srv.Close(); err != nil {
					log.Error("close server: " + err.Error())
				}
			default:
				log.Info("Unknown command — type 'help' for the list.", "input", line)
			}
		}
	}()
}

func printStartupBanner() {
	fmt.Println()
	fmt.Printf("  %s%sTM-Dragonfly%s  multiversion Bedrock server\n", cBold, cLime, cReset)
	fmt.Printf("  %ssupported%s Bedrock %s   %sby TrueTemm%s\n", cLime, cReset, bedrockRange, cGray, cReset)
	fmt.Println()
}

func printHelp() {
	fmt.Printf("%s%s TM-Dragonfly console %s\n", cBold, cLime, cReset)
	for _, c := range [][2]string{
		{"help", "show this list"},
		{"list", "online players and their versions"},
		{"status", "uptime, TPS, load and memory"},
		{"version", "server build and supported versions"},
		{"about", "core name, author and version range"},
		{"weather <type>", "clear, rain or thunder"},
		{"time set <t>", "day, noon, night, midnight or ticks"},
		{"op <nick>", "grant operator (in-game: weather, time, gm, tp)"},
		{"deop <nick>", "revoke operator"},
		{"say <message>", "broadcast a message to everyone"},
		{"stop", "shut the server down"},
	} {
		fmt.Printf("  %s%-16s%s %s\n", cLime, c[0], cReset, c[1])
	}
}

func printAbout() {
	fmt.Printf("%s%sTM-Dragonfly%s — multiversion Bedrock server by %sTrueTemm%s\n", cBold, cLime, cReset, cGray, cReset)
	fmt.Printf("  Bedrock %s on a single listener\n", bedrockRange)
	printVersion()
}

func setWeather(srv *server.Server, arg string) {
	w := srv.World()
	switch arg {
	case "clear", "sun":
		w.StopThundering()
		w.StopRaining()
	case "rain":
		w.StartRaining(time.Hour)
	case "thunder", "storm":
		w.StartThundering(time.Hour)
	default:
		fmt.Println("usage: weather <clear|rain|thunder>")
		return
	}
	fmt.Println("weather set to", arg)
}

func setTime(srv *server.Server, arg string) {
	arg = strings.TrimPrefix(arg, "set ") // allow "time set day"
	t, ok := parseTicks(arg)
	if !ok {
		fmt.Println("usage: time set <day|noon|night|midnight|ticks>")
		return
	}
	srv.World().SetTime(t)
	fmt.Println("time set to", arg)
}

func parseTicks(s string) (int, bool) {
	switch s {
	case "day":
		return 1000, true
	case "noon":
		return 6000, true
	case "night":
		return 13000, true
	case "midnight":
		return 18000, true
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n, true
	}
	return 0, false
}

func printList(srv *server.Server) {
	var names []string
	for p := range srv.Players(nil) {
		names = append(names, fmt.Sprintf("%s (%s)", p.Name(), p.GameVersion()))
	}
	sort.Strings(names)
	fmt.Printf("%s%sOnline: %d%s\n", cBold, cLime, len(names), cReset)
	for _, n := range names {
		fmt.Printf("  %s\n", n)
	}
}

func printVersion() {
	fmt.Printf("%s%sTM-Dragonfly%s  build %s\n", cBold, cLime, cReset, buildStamp())
	fmt.Printf("  multiversion: Bedrock %s%s%s (native protocol %d)\n", cLime, bedrockRange, cReset, protocol.CurrentProtocol)
}

func buildStamp() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	var revision, date string
	modified := false
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.time":
			date = s.Value
		case "vcs.modified":
			modified = s.Value == "true"
		}
	}
	if revision == "" {
		return "unknown"
	}
	stamp := revision[:min(len(revision), 7)]
	if d, err := time.Parse(time.RFC3339, date); err == nil {
		stamp += " " + d.Local().Format("2006-01-02 15:04")
	}
	if modified {
		stamp += " (modified)"
	}
	return stamp
}

func readConfig(log *slog.Logger) (server.UserConfig, server.Config, error) {
	c := server.DefaultConfig()
	var zero server.Config
	if _, err := os.Stat("config.toml"); os.IsNotExist(err) {
		data, err := toml.Marshal(c)
		if err != nil {
			return c, zero, fmt.Errorf("encode default config: %v", err)
		}
		if err := os.WriteFile("config.toml", data, 0644); err != nil {
			return c, zero, fmt.Errorf("create default config: %v", err)
		}
		conf, err := c.Config(log)
		return c, conf, err
	}
	data, err := os.ReadFile("config.toml")
	if err != nil {
		return c, zero, fmt.Errorf("read config: %v", err)
	}
	if err := toml.Unmarshal(data, &c); err != nil {
		return c, zero, fmt.Errorf("decode config: %v", err)
	}
	conf, err := c.Config(log)
	return c, conf, err
}
