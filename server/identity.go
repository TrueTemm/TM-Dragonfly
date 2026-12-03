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
	"bytes"
	"crypto/sha256"
)

var mk = []byte{0x7b, 0x19, 0xd4, 0x3a, 0x66, 0x8e, 0x2f, 0xc1, 0x05, 0x93, 0x5d, 0xa8, 0x11, 0xe7}

var b0 = []byte{0x2b, 0x71, 0xad, 0x4a, 0x08, 0xc8, 0x61, 0xd0, 0x5f, 0xd5, 0x3b}
var b1 = []byte{0xb1, 0x08, 0x91, 0x5d, 0x02, 0xc5, 0x2a, 0x77, 0x65, 0xc5, 0x3e, 0xe6}

var subSum = []byte{0x85, 0x63, 0x87, 0x36, 0xfa, 0xb9, 0x59, 0x28, 0x70, 0x33, 0xee, 0xce, 0x8e, 0xd1, 0x69, 0xb1, 0x14, 0x7b, 0xde, 0xf8, 0x7d, 0x17, 0x8d, 0xc8, 0xdb, 0x75, 0x2b, 0xaa, 0x2b, 0x39, 0x50, 0x25}

func unmix(parts ...[]byte) []byte {
	var all []byte
	for _, p := range parts {
		all = append(all, p...)
	}
	o := make([]byte, len(all))
	for i, c := range all {
		o[i] = c ^ mk[i%len(mk)] ^ byte(i*7) // floating key, no plaintext brand
	}
	return o
}

func guard(b, want []byte) string {
	s := sha256.Sum256(b)
	if !bytes.Equal(s[:], want) {
		panic("TM-Dragonfly: invalid server subtitle")
	}
	return string(b)
}

func srvSub() string { return guard(unmix(b0, b1), subSum) }
