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
	"strconv"
	"strings"

	"github.com/df-mc/dragonfly/multiversion/v2235"
	"github.com/sandertv/gophertunnel/minecraft"
)

type statusProvider struct {
	name, subName string
}

func (p statusProvider) ServerStatus(playerCount, maxPlayers int) minecraft.ServerStatus {
	return minecraft.ServerStatus{
		ServerName:    p.name,
		ServerSubName: p.subName,
		PlayerCount:   playerCount,
		MaxPlayers:    maxPlayers,
	}
}

var advertisedProtocol = v2235.Protocol{Version: 2259}

type statusNetwork struct{ minecraft.Network }

func (n statusNetwork) Listen(address string) (minecraft.NetworkListener, error) {
	listener, err := n.Network.Listen(address)
	if err != nil {
		return nil, err
	}
	return statusNetworkListener{NetworkListener: listener}, nil
}

type statusNetworkListener struct{ minecraft.NetworkListener }

func (l statusNetworkListener) PongData(data []byte) {
	fields := strings.SplitN(string(data), ";", 5)
	if len(fields) == 5 && fields[0] == "MCPE" {
		fields[2] = strconv.FormatInt(int64(advertisedProtocol.ID()), 10)
		fields[3] = advertisedProtocol.Ver()
		data = []byte(strings.Join(fields, ";"))
	}
	l.NetworkListener.PongData(data)
}
