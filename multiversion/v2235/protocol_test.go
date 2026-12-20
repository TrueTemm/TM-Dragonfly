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

package v2235

import (
	"bytes"
	"testing"

	"github.com/df-mc/dragonfly/multiversion/native"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func TestCommandMessageHasOptionalRawText(t *testing.T) {
	message := commandMessage{
		CommandOutputMessage: protocol.CommandOutputMessage{Message: "ok", Success: true},
		raw:                  protocol.Option("{}"),
	}
	buf := new(bytes.Buffer)
	message.Marshal(protocol.NewWriter(buf, 0))
	want := []byte{2, 'o', 'k', 1, 0, 1, 2, '{', '}'}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("command message = %x, want %x", buf.Bytes(), want)
	}
	var got commandMessage
	got.Marshal(protocol.NewReader(buf, 0, true))
	raw, present := got.raw.Value()
	if buf.Len() != 0 || !present || raw != "{}" || got.Message != "ok" || !got.Success {
		t.Fatalf("command message decoded as %#v", got)
	}
}

func TestJoinInformationHasManagedChatSlot(t *testing.T) {
	p := Protocol{}
	source := &packet.StartGame{
		GameRules:             []protocol.GameRule{{Name: "doDaylightCycle", Value: true}},
		ServerJoinInformation: protocol.Option(protocol.ServerJoinInformation{}),
		ServerID:              "preview",
	}
	out := p.ConvertFromLatest(source, nil)[0].(*startGame)
	stable, preview := new(bytes.Buffer), new(bytes.Buffer)
	out.StartGame.Marshal((native.Protocol{}).NewWriter(stable, 0))
	out.Marshal(p.NewWriter(preview, 0))
	tail := []byte{0, 0, 0, 7, 'p', 'r', 'e', 'v', 'i', 'e', 'w', 0, 0, 0}
	if !bytes.HasSuffix(stable.Bytes(), tail) {
		t.Fatalf("unexpected stable join information: %x", stable.Bytes())
	}
	offset := stable.Len() - len(tail) + 3
	want := append(append([]byte(nil), stable.Bytes()[:offset]...), 0)
	want = append(want, stable.Bytes()[offset:]...)
	if !bytes.Equal(preview.Bytes(), want) {
		t.Fatalf("preview join information = %x, want %x", preview.Bytes(), want)
	}
	in := p.Packets(false)[packet.IDStartGame]()
	in.Marshal(p.NewReader(preview, 0, true))
	got := p.ConvertToLatest(in, nil)[0].(*packet.StartGame)
	if preview.Len() != 0 || got.ServerID != source.ServerID || len(got.GameRules) != 1 || got.GameVersion != p.Ver() {
		t.Fatalf("start game decoded as %#v", got)
	}
}

func TestBlockUpdatesKeepPreviewFlags(t *testing.T) {
	p := Protocol{}
	for _, check := range []struct {
		stable, preview packet.Packet
	}{
		{&packet.CommandBlockUpdate{}, &commandBlockUpdate{rawOutput: true}},
		{&native.StructureBlockUpdate{}, &structureBlockUpdate{keepVoid: true}},
	} {
		stable, preview := new(bytes.Buffer), new(bytes.Buffer)
		check.stable.Marshal(protocol.NewWriter(stable, 0))
		check.preview.Marshal(protocol.NewWriter(preview, 0))
		want := append(stable.Bytes(), 1)
		if !bytes.Equal(preview.Bytes(), want) {
			t.Fatalf("packet %d = %x, want %x", check.preview.ID(), preview.Bytes(), want)
		}
		in := p.Packets(true)[check.preview.ID()]()
		in.Marshal(p.NewReader(preview, 0, true))
		if preview.Len() != 0 {
			t.Fatalf("packet %d left %d bytes", in.ID(), preview.Len())
		}
	}
}

func TestPreviewEditorPackFlags(t *testing.T) {
	p := Protocol{Version: 2239}
	source := &packet.ResourcePackStack{IncludeEditorPacks: true}
	buf := new(bytes.Buffer)
	out := p.ConvertFromLatest(source, nil)[0]
	out.Marshal(p.NewWriter(buf, 0))
	if got := buf.Bytes()[buf.Len()-1]; got != 1 {
		t.Fatalf("editor pack flags = %d, want 1", got)
	}
	buf.Bytes()[buf.Len()-1] = 3
	in := p.Packets(false)[packet.IDResourcePackStack]().(*resourcePackStack)
	in.Marshal(p.NewReader(buf, 0, true))
	converted := p.ConvertToLatest(in, nil)[0].(*packet.ResourcePackStack)
	if buf.Len() != 0 || in.editorPacks != 3 || !converted.IncludeEditorPacks || converted.BaseGameVersion != p.Ver() {
		t.Fatalf("resource stack decoded as %#v", in)
	}
}

func TestPreviewMusicRequestAndLocalResponse(t *testing.T) {
	for _, id := range []int32{2238, 2239} {
		p := Protocol{Version: id}
		request := &MusicPlaybackRequest{RequestID: 0x0201, SoundName: "disc"}
		buf := new(bytes.Buffer)
		request.Marshal(p.NewWriter(buf, 0))
		want := []byte{1, 2, 0, 0, 4, 'd', 'i', 's', 'c'}
		if !bytes.Equal(buf.Bytes(), want) {
			t.Fatalf("request = %x, want %x", buf.Bytes(), want)
		}
		in := p.Packets(true)[IDMusicPlaybackRequest]()
		in.Marshal(p.NewReader(buf, 0, true))
		if buf.Len() != 0 || *p.ConvertToLatest(in, nil)[0].(*MusicPlaybackRequest) != *request {
			t.Fatal("music request did not round trip")
		}
		response := &MusicPlaybackResponse{RequestID: request.RequestID}
		p.ConvertFromLatest(response, nil)[0].Marshal(p.NewWriter(buf, 0))
		want = []byte{1, 2, 0, 0, 0, 0, 0}
		if !bytes.Equal(buf.Bytes(), want) {
			t.Fatalf("response = %x, want %x", buf.Bytes(), want)
		}
		in = p.Packets(false)[idMusicPlaybackResponse]()
		in.Marshal(p.NewReader(buf, 0, true))
		if buf.Len() != 0 || *in.(*MusicPlaybackResponse) != *response {
			t.Fatal("music response did not round trip")
		}
	}
}

func TestDiscPressKeepsReservedActionLayout(t *testing.T) {
	p := Protocol{Version: 2238}
	var action protocol.StackRequestAction = &protocol.CraftReservedStackRequestAction{
		ReservedID: "disc", NumberOfCrafts: 2,
	}
	buf := new(bytes.Buffer)
	p.NewWriter(buf, 0).StackRequestAction(&action)
	want := []byte{16, 18, 4, 'd', 'i', 's', 'c', 2}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("disc press = %x, want %x", buf.Bytes(), want)
	}
	var got protocol.StackRequestAction
	p.NewReader(buf, 0, true).StackRequestAction(&got)
	if buf.Len() != 0 || *got.(*protocol.CraftReservedStackRequestAction) != *action.(*protocol.CraftReservedStackRequestAction) {
		t.Fatal("disc press did not round trip")
	}
}

func TestPreview2250TextQueue(t *testing.T) {
	p := Protocol{Version: 2250}
	source := &packet.Text{
		TextType: packet.TextTypeJukeboxPopup, Message: "record", Parameters: []string{"disc"}, XUID: "42",
	}
	out := p.ConvertFromLatest(source, nil)[0].(*text2250)
	out.queue = protocol.Option(true)
	buf := new(bytes.Buffer)
	out.Marshal(p.NewWriter(buf, 0))
	want := []byte{0, 2, 4, 6, 'r', 'e', 'c', 'o', 'r', 'd', 1, 4, 'd', 'i', 's', 'c', 1, 1, 2, '4', '2', 0, 0}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("queued text = %x, want %x", buf.Bytes(), want)
	}
	in := p.Packets(true)[packet.IDText]().(*text2250)
	in.Marshal(p.NewReader(buf, 0, true))
	queue, present := in.queue.Value()
	if buf.Len() != 0 || !present || !queue || in.XUID != "42" || len(in.Parameters) != 1 {
		t.Fatalf("queued text decoded as %#v", in)
	}
}

func TestPreview2250AppendsDelayAndTransferSettings(t *testing.T) {
	p := Protocol{Version: 2250}
	for _, test := range []struct {
		stable, preview packet.Packet
		suffix          []byte
	}{
		{&packet.PlaySound{}, &playSound2250{startDelay: protocol.Option(float32(0.5))}, []byte{1, 0, 0, 0, 0x3f}},
		{&packet.Transfer{}, &transfer2250{settings: protocol.Option(transferSettings{
			title: protocol.Option("join"),
		})}, []byte{1, 1, 4, 'j', 'o', 'i', 'n', 0, 0, 0, 0, 0, 0}},
		{&packet.SetPassengerOfBlock{Data: protocol.Option(protocol.PassengerOfBlockData{})},
			&passenger2250{SetPassengerOfBlock: packet.SetPassengerOfBlock{Data: protocol.Option(protocol.PassengerOfBlockData{})},
				blockType: 0x201}, []byte{1, 2, 0, 0, 0, 0, 0, 0}},
	} {
		stable, preview := new(bytes.Buffer), new(bytes.Buffer)
		test.stable.Marshal(protocol.NewWriter(stable, 0))
		test.preview.Marshal(p.NewWriter(preview, 0))
		want := append(stable.Bytes(), test.suffix...)
		if !bytes.Equal(preview.Bytes(), want) {
			t.Fatalf("packet %d = %x, want %x", test.preview.ID(), preview.Bytes(), want)
		}
		in := p.Packets(false)[test.preview.ID()]()
		in.Marshal(p.NewReader(preview, 0, true))
		if preview.Len() != 0 {
			t.Fatalf("packet %d left %d bytes", in.ID(), preview.Len())
		}
	}
}

func TestPreview2259NetworkSettings(t *testing.T) {
	settings := &packet.NetworkSettings{CompressionThreshold: 1, CompressionAlgorithm: 1}
	for _, test := range []struct {
		version int32
		want    []byte
	}{
		{2250, []byte{1, 0, 1, 0, 0, 0, 0, 0, 0, 0}},
		{2259, []byte{1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0}},
		{2272, []byte{1, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0}},
	} {
		p := Protocol{Version: test.version}
		buf := new(bytes.Buffer)
		p.ConvertFromLatest(settings, nil)[0].Marshal(p.NewWriter(buf, 0))
		if !bytes.Equal(buf.Bytes(), test.want) {
			t.Fatalf("protocol %d network settings = %x, want %x", test.version, buf.Bytes(), test.want)
		}
		in := p.Packets(false)[packet.IDNetworkSettings]()
		in.Marshal(p.NewReader(buf, 0, true))
		if decoded := p.ConvertToLatest(in, nil)[0].(*packet.NetworkSettings); buf.Len() != 0 || *decoded != *settings {
			t.Fatalf("protocol %d network settings = %#v with %d bytes left", test.version, decoded, buf.Len())
		}
	}
}

func TestPreview2259ChatRoom(t *testing.T) {
	p := Protocol{Version: 2259}
	in := p.Packets(true)[idChat]().(*chat)
	buf := bytes.NewBuffer([]byte{1, 'k', 1, 's', 1, 'm', 1, 't', 1, 'r', 1, 'a', 1, 'g', 1, 1, 'c', 0})
	in.Marshal(p.NewReader(buf, 0, true))
	if room, present := in.room.Value(); buf.Len() != 0 || !present || room != "c" || in.authorName != "a" || in.signature != "g" {
		t.Fatalf("chat decoded as %#v with %d bytes left", in, buf.Len())
	}
	if converted := p.ConvertToLatest(in, nil); len(converted) != 0 {
		t.Fatalf("managed chat should be disabled, got %v", converted)
	}
}

func TestPreview2259SoundAttachment(t *testing.T) {
	p := Protocol{Version: 2259}
	out := p.ConvertFromLatest(&packet.PlaySound{}, nil)[0].(*playSound2250)
	out.attachRuntimeID = protocol.Option(uint64(300))
	old, buf := new(bytes.Buffer), new(bytes.Buffer)
	(&playSound2250{}).Marshal(p.NewWriter(old, 0))
	out.Marshal(p.NewWriter(buf, 0))
	if want := append(old.Bytes(), 1, 0xac, 2); !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("attached sound = %x, want %x", buf.Bytes(), want)
	}
	in := p.Packets(false)[packet.IDPlaySound]().(*playSound2250)
	in.Marshal(p.NewReader(buf, 0, true))
	if id, present := in.attachRuntimeID.Value(); buf.Len() != 0 || !present || id != 300 {
		t.Fatalf("attached sound decoded as %#v with %d bytes left", in, buf.Len())
	}
}

func TestPreview2269DropsMotionPredictionHints(t *testing.T) {
	old, current := Protocol{Version: 2259}, Protocol{Version: 2269}
	pk := &packet.MotionPredictionHints{}
	if old.Packets(false)[pk.ID()] == nil || len(old.ConvertFromLatest(pk, nil)) != 1 {
		t.Fatal("protocol 2259 lost motion prediction hints")
	}
	if current.Packets(false)[pk.ID()] != nil || len(current.ConvertFromLatest(pk, nil)) != 0 {
		t.Fatal("protocol 2269 still accepts motion prediction hints")
	}
}

func TestPreview2269AudioFadeOut(t *testing.T) {
	old, current := Protocol{Version: 2259}, Protocol{Version: 2269}
	pk := &packet.ClientboundPlayAudioContent{SharedMetadata: "share", PlaybackContent: "play", PlaybackType: "music"}
	before, after := new(bytes.Buffer), new(bytes.Buffer)
	old.ConvertFromLatest(pk, nil)[0].Marshal(old.NewWriter(before, 0))
	out := current.ConvertFromLatest(pk, nil)[0].(*playAudio2250)
	out.fadeOut = protocol.Option(float32(0.5))
	out.Marshal(current.NewWriter(after, 0))
	if want := append(before.Bytes(), 1, 0, 0, 0, 0x3f); !bytes.Equal(after.Bytes(), want) {
		t.Fatalf("audio fade out = %x, want %x", after.Bytes(), want)
	}
	in := current.Packets(false)[pk.ID()]().(*playAudio2250)
	in.Marshal(current.NewReader(after, 0, true))
	if delay, present := in.fadeOut.Value(); after.Len() != 0 || !present || delay != 0.5 || in.PlaybackType != "music" {
		t.Fatalf("audio fade out decoded as %#v with %d bytes left", in, after.Len())
	}
}

func TestPreview2269HasNoGlobalChatSlot(t *testing.T) {
	p := Protocol{Version: 2269}
	source := &packet.StartGame{ServerJoinInformation: protocol.Option(protocol.ServerJoinInformation{}), ServerID: "preview"}
	out := p.ConvertFromLatest(source, nil)[0].(*startGame)
	out.managedChat, out.globalChat = protocol.Option(true), true
	buf := new(bytes.Buffer)
	out.Marshal(p.NewWriter(buf, 0))
	tail := []byte{1, 1, 7, 'p', 'r', 'e', 'v', 'i', 'e', 'w', 0, 0, 0}
	if !bytes.HasSuffix(buf.Bytes(), tail) {
		t.Fatalf("join information = %x", buf.Bytes())
	}
	in := p.Packets(false)[packet.IDStartGame]().(*startGame)
	in.Marshal(p.NewReader(buf, 0, true))
	if buf.Len() != 0 || in.globalChat || in.ServerID != source.ServerID {
		t.Fatalf("decoded join information = %#v", in)
	}
}

func TestPreview2269ResourcePackPremiumFlag(t *testing.T) {
	p := Protocol{Version: 2269}
	source := &packet.ResourcePacksInfo{TexturePacks: []protocol.TexturePackInfo{{Version: "1", DownloadURL: "url"}, {Version: "2", DownloadURL: "cdn"}}}
	out := p.ConvertFromLatest(source, nil)[0]
	buf := new(bytes.Buffer)
	out.Marshal(p.NewWriter(buf, 0))
	want := append(make([]byte, 20), 0, 2)
	for _, pack := range source.TexturePacks {
		want = append(want, make([]byte, 16)...)
		want = append(want, 1, pack.Version[0])
		want = append(want, make([]byte, 15)...)
		want = append(want, 3)
		want = append(want, pack.DownloadURL...)
	}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("resource packs = %x, want %x", buf.Bytes(), want)
	}
	in := p.Packets(false)[packet.IDResourcePacksInfo]()
	in.Marshal(p.NewReader(buf, 0, true))
	got := p.ConvertToLatest(in, nil)[0].(*packet.ResourcePacksInfo)
	if buf.Len() != 0 || len(got.TexturePacks) != 2 || got.TexturePacks[1] != source.TexturePacks[1] {
		t.Fatalf("decoded resource packs = %#v", got)
	}
}

func TestStable2671NetworkSettings(t *testing.T) {
	p := Protocol{Version: 2259}
	if p.ID() != 2259 || p.Ver() != "1.26.71" {
		t.Fatalf("stable protocol = %d %s", p.ID(), p.Ver())
	}
	source := &packet.NetworkSettings{CompressionThreshold: 256, CompressionAlgorithm: 1}
	buf := new(bytes.Buffer)
	p.ConvertFromLatest(source, nil)[0].Marshal(p.NewWriter(buf, 0))
	want := []byte{0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("network settings = %x, want %x", buf.Bytes(), want)
	}
}

func TestPreview2272GlobalChatSlot(t *testing.T) {
	p := Protocol{Version: 2272}
	if p.ID() != 2272 || p.Ver() != "1.27.0.22" {
		t.Fatalf("preview protocol = %d %s", p.ID(), p.Ver())
	}
	source := &packet.StartGame{ServerJoinInformation: protocol.Option(protocol.ServerJoinInformation{}), ServerID: "preview"}
	out := p.ConvertFromLatest(source, nil)[0].(*startGame)
	out.managedChat, out.globalChat = protocol.Option(true), true
	buf := new(bytes.Buffer)
	out.Marshal(p.NewWriter(buf, 0))
	tail := []byte{1, 1, 1, 7, 'p', 'r', 'e', 'v', 'i', 'e', 'w', 0, 0, 0}
	if !bytes.HasSuffix(buf.Bytes(), tail) {
		t.Fatalf("join information = %x", buf.Bytes())
	}
	in := p.Packets(false)[packet.IDStartGame]().(*startGame)
	in.Marshal(p.NewReader(buf, 0, true))
	if enabled, present := in.managedChat.Value(); buf.Len() != 0 || !present || !enabled || !in.globalChat || in.ServerID != source.ServerID {
		t.Fatalf("decoded join information = %#v", in)
	}
}

func TestResourcePackFormatOutsidePreview2269(t *testing.T) {
	for _, id := range []int32{2259, 2272} {
		p := Protocol{Version: id}
		source := &packet.ResourcePacksInfo{TexturePacks: []protocol.TexturePackInfo{{Version: "1", DownloadURL: "url", RTXEnabled: true}}}
		out := p.ConvertFromLatest(source, nil)[0]
		got, want := new(bytes.Buffer), new(bytes.Buffer)
		out.Marshal(p.NewWriter(got, 0))
		source.Marshal(protocol.NewWriter(want, 0))
		if !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Fatalf("protocol %d resource packs = %x, want %x", id, got.Bytes(), want.Bytes())
		}
		in := p.Packets(false)[packet.IDResourcePacksInfo]()
		in.Marshal(p.NewReader(got, 0, true))
		decoded := p.ConvertToLatest(in, nil)[0].(*packet.ResourcePacksInfo)
		if got.Len() != 0 || len(decoded.TexturePacks) != 1 || decoded.TexturePacks[0] != source.TexturePacks[0] {
			t.Fatalf("protocol %d decoded resource packs = %#v", id, decoded)
		}
	}
}
