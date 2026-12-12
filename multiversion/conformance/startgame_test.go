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

package conformance

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/df-mc/dragonfly/multiversion/blockpalette"
	"github.com/df-mc/dragonfly/multiversion/native"
	"github.com/df-mc/dragonfly/multiversion/v1001"
	"github.com/df-mc/dragonfly/multiversion/v2168"
	"github.com/df-mc/dragonfly/multiversion/v2169"
	"github.com/df-mc/dragonfly/multiversion/v2193"
	"github.com/df-mc/dragonfly/multiversion/v2216"
	"github.com/df-mc/dragonfly/multiversion/v2235"
	"github.com/df-mc/dragonfly/multiversion/v630"
	"github.com/df-mc/dragonfly/multiversion/v649"
	"github.com/df-mc/dragonfly/multiversion/v662"
	"github.com/df-mc/dragonfly/multiversion/v671"
	"github.com/df-mc/dragonfly/multiversion/v685"
	"github.com/df-mc/dragonfly/multiversion/v686"
	"github.com/df-mc/dragonfly/multiversion/v712"
	"github.com/df-mc/dragonfly/multiversion/v729"
	"github.com/df-mc/dragonfly/multiversion/v748"
	"github.com/df-mc/dragonfly/multiversion/v766"
	"github.com/df-mc/dragonfly/multiversion/v776"
	"github.com/df-mc/dragonfly/multiversion/v786"
	"github.com/df-mc/dragonfly/multiversion/v800"
	"github.com/df-mc/dragonfly/multiversion/v818"
	"github.com/df-mc/dragonfly/multiversion/v819"
	"github.com/df-mc/dragonfly/multiversion/v827"
	"github.com/df-mc/dragonfly/multiversion/v844"
	"github.com/df-mc/dragonfly/multiversion/v859"
	"github.com/df-mc/dragonfly/multiversion/v898"
	"github.com/df-mc/dragonfly/multiversion/v924"
	"github.com/df-mc/dragonfly/multiversion/v944"
	"github.com/df-mc/dragonfly/multiversion/v975"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func protocols() []minecraft.Protocol {
	return []minecraft.Protocol{
		v630.Protocol{Version: 589}, v630.Protocol{Version: 594}, v630.Protocol{Version: 598}, v630.Protocol{Version: 609}, v630.Protocol{Version: 618}, v630.Protocol{Version: 622}, v630.Protocol{}, v649.Protocol{}, v662.Protocol{}, v671.Protocol{}, v685.Protocol{}, v686.Protocol{}, v712.Protocol{}, v729.Protocol{}, v748.Protocol{}, v766.Protocol{}, v776.Protocol{}, v786.Protocol{Preview24: true}, v786.Protocol{}, v800.Protocol{}, v818.Protocol{}, v819.Protocol{},
		v827.Protocol{}, v844.Protocol{}, v859.Protocol{}, v859.Protocol{Patch124: true}, v898.Protocol{Preview28: true}, v898.Protocol{}, v924.Protocol{}, v944.Protocol{}, v975.Protocol{}, v1001.Protocol{Preview28: true}, v1001.Protocol{}, v2168.Protocol{PreviewVersion: 2138}, v2168.Protocol{PreviewVersion: 2144}, v2168.Protocol{PreviewVersion: 2164}, v2168.Protocol{}, v2169.Protocol{}, v2169.Protocol{Version: 2171}, v2169.Protocol{Version: 2177}, v2169.Protocol{Version: 2181}, v2169.Protocol{Version: 2187}, v2193.Preview2192{}, v2193.Protocol{}, v2216.Protocol{Version: 2207}, v2216.Protocol{Version: 2208}, v2216.Protocol{Version: 2211}, v2216.Protocol{}, native.Preview2223{}, native.Protocol{}, v2235.Protocol{}, v2235.Protocol{Version: 2238}, v2235.Protocol{Version: 2239}, v2235.Protocol{Version: 2250}, v2235.Protocol{Version: 2259}, v2235.Protocol{Version: 2269}, v2235.Protocol{Version: 2272},
	}
}

func legacy(proto minecraft.Protocol) bool { return proto.ID() < 900 }

func TestStartGameUsesBlockNetworkIDHashes(t *testing.T) {
	for _, proto := range protocols() {
		out := proto.ConvertFromLatest(&packet.StartGame{}, nil)
		if len(out) != 1 {
			t.Fatalf("protocol %v: StartGame converted into %v packets, want exactly 1", proto.ID(), len(out))
		}
		remapped := blockpalette.Supported(uint32(proto.ID())) && proto.ID() > 630
		field := reflect.ValueOf(out[0]).Elem().FieldByName("UseBlockNetworkIDHashes")
		if !field.IsValid() {
			t.Fatalf("protocol %v: converted StartGame (%T) has no UseBlockNetworkIDHashes field", proto.ID(), out[0])
		}
		if field.Bool() != remapped {
			t.Errorf("protocol %v: StartGame.UseBlockNetworkIDHashes = %v but blockpalette.Supported = %v — the "+
				"flag and the chunk palette must agree; a mismatch renders the world invisible and uncollidable "+
				"(see this test's doc comment)", proto.ID(), field.Bool(), remapped)
		}
	}
}

func TestStartGameReportsOwnVersion(t *testing.T) {
	seen := make(map[string]int32)
	for _, proto := range protocols() {
		out := proto.ConvertFromLatest(&packet.StartGame{}, nil)
		if len(out) != 1 {
			t.Fatalf("protocol %v: StartGame converted into %v packets, want exactly 1", proto.ID(), len(out))
		}
		if _, native := out[0].(*packet.StartGame); native {
			if legacy(proto) {
				t.Fatalf("protocol %v: a 1.21.x package must convert StartGame, but it passed through", proto.ID())
			}

			continue
		}
		v := reflect.ValueOf(out[0]).Elem()
		base, game := v.FieldByName("BaseGameVersion"), v.FieldByName("GameVersion")
		if !base.IsValid() || !game.IsValid() {
			t.Fatalf("protocol %v: converted StartGame (%T) is missing a version field", proto.ID(), out[0])
		}
		if base.String() == "" || base.String() != game.String() {
			t.Errorf("protocol %v: BaseGameVersion=%q GameVersion=%q, want both set and equal",
				proto.ID(), base.String(), game.String())
			continue
		}

		if other, dup := seen[base.String()]; dup && !(other == 818 && proto.ID() == 819) {
			t.Errorf("protocol %v reports version %q, already claimed by protocol %v — a transcribed sibling "+
				"package almost certainly kept its ancestor's version string", proto.ID(), base.String(), other)
			continue
		}
		seen[base.String()] = proto.ID()
	}
}

func TestPreview897Versions(t *testing.T) {
	p := v898.Protocol{Preview28: true}
	source := &packet.ResourcePackStack{BaseGameVersion: "1.21.130"}
	stack := p.ConvertFromLatest(source, nil)[0].(*packet.ResourcePackStack)
	game := p.ConvertFromLatest(&packet.StartGame{}, nil)[0].(*v898.StartGame)
	if p.ID() != 897 || stack.BaseGameVersion != p.Ver() || game.GameVersion != p.Ver() || game.BaseGameVersion != p.Ver() {
		t.Fatalf("preview %d reports versions %q, %q, %q", p.ID(), stack.BaseGameVersion, game.GameVersion, game.BaseGameVersion)
	}
	if source.BaseGameVersion != "1.21.130" {
		t.Fatal("source pack stack version changed")
	}
}

func TestPreview998Presence(t *testing.T) {
	p := v1001.Protocol{Preview28: true}
	source := &packet.StartGame{
		ServerID: "server",
		ServerJoinInformation: protocol.Option(protocol.ServerJoinInformation{
			PresenceInfo: protocol.Option(protocol.PresenceInfo{RichPresenceID: protocol.Option("rich")}),
		}),
	}
	buf := new(bytes.Buffer)
	p.ConvertFromLatest(source, nil)[0].Marshal(p.NewWriter(buf, 0))
	tail := []byte("\x01\x00\x00\x01\x00\x00\x04rich\x06server\x00\x00\x00")
	if !bytes.HasSuffix(buf.Bytes(), tail) {
		t.Fatalf("presence and server fields differ from %x", tail)
	}
	packetBytes := append([]byte(nil), buf.Bytes()[:buf.Len()-len(tail)]...)
	packetBytes = append(packetBytes, "\x01\x00\x00\x01\x03exp\x05world\x04rich\x06server\x00\x00\x00"...)
	input := bytes.NewBuffer(packetBytes)
	pk := p.Packets(false)[packet.IDStartGame]()
	pk.Marshal(p.NewReader(input, 0, true))
	game := p.ConvertToLatest(pk, nil)[0].(*packet.StartGame)
	join, _ := game.ServerJoinInformation.Value()
	presence, _ := join.PresenceInfo.Value()
	rich, _ := presence.RichPresenceID.Value()
	if input.Len() != 0 || game.GameVersion != p.Ver() || game.ServerID != source.ServerID || rich != "rich" {
		t.Fatalf("decoded version %q, server %q, presence %q, %d trailing bytes", game.GameVersion, game.ServerID, rich, input.Len())
	}
}

func TestPreview2223StartGameVersion(t *testing.T) {
	p := native.Preview2223{}
	source := &packet.StartGame{BaseGameVersion: "1.26.60", GameVersion: "1.26.60"}
	got := p.ConvertFromLatest(source, nil)[0].(*packet.StartGame)
	if got.BaseGameVersion != p.Ver() || got.GameVersion != p.Ver() {
		t.Fatalf("preview version = %q / %q", got.BaseGameVersion, got.GameVersion)
	}
	if source.GameVersion != "1.26.60" {
		t.Fatal("source game version changed")
	}
}
