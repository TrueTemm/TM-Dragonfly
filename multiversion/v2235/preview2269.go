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
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type resourcePacksInfo2269 struct {
	packet.ResourcePacksInfo
	packs []texturePackInfo2269
}

func (pk *resourcePacksInfo2269) Marshal(io protocol.IO) {
	io.Bool(&pk.TexturePackRequired)
	io.Bool(&pk.HasAddons)
	io.Bool(&pk.HasScripts)
	io.Bool(&pk.ForceDisableVibrantVisuals)
	io.UUID(&pk.WorldTemplateUUID)
	io.String(&pk.WorldTemplateVersion)
	if pk.packs == nil {
		pk.packs = make([]texturePackInfo2269, len(pk.TexturePacks))
		for i, pack := range pk.TexturePacks {
			pk.packs[i].TexturePackInfo = pack
		}
	}
	protocol.Slice(io, &pk.packs)
	pk.TexturePacks = make([]protocol.TexturePackInfo, len(pk.packs))
	for i, pack := range pk.packs {
		pk.TexturePacks[i] = pack.TexturePackInfo
	}
}

type texturePackInfo2269 struct {
	protocol.TexturePackInfo
	premium bool
}

func (pack *texturePackInfo2269) Marshal(io protocol.IO) {
	pack.TexturePackInfo.Marshal(texturePackInfoIO{IO: io, pack: pack})
}

type texturePackInfoIO struct {
	protocol.IO
	pack *texturePackInfo2269
}

func (io texturePackInfoIO) String(value *string) {
	if value == &io.pack.DownloadURL {
		io.Bool(&io.pack.premium)
	}
	io.IO.String(value)
}
