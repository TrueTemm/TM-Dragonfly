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

package v2169

import (
	"github.com/df-mc/dragonfly/multiversion/v2193"
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

type InventoryTransaction struct {
	packet.InventoryTransaction
	compact bool
}

func (pk *InventoryTransaction) Marshal(io protocol.IO) {
	io.Varint32(&pk.LegacyRequestID)
	hasLegacy := pk.LegacyRequestID < -1 && (pk.LegacyRequestID&1) == 0
	io.Bool(&hasLegacy)
	if hasLegacy {
		protocol.Slice(io, &pk.LegacySetItemSlots)
	}
	if !pk.compact {
		transactionPresence(io, "inventory transaction type")
	}
	io.TransactionDataType(&pk.TransactionData)
	if pk.compact {
		protocol.Slice(io, &pk.Actions)
	} else {
		transactionPresence(io, "inventory transaction actions")
		actions := inventoryActions(pk.Actions)
		protocol.Slice(io, &actions)
		pk.Actions = latestInventoryActions(actions)
	}

	if use, ok := pk.TransactionData.(*protocol.UseItemTransactionData); ok {
		useItemTransactionData(io, use)
		return
	}
	v2193.TransactionBody(io, pk.TransactionData)
}

func toLatestInventoryTransaction(pk *InventoryTransaction) *packet.InventoryTransaction {
	out := pk.InventoryTransaction
	return &out
}

func transactionPresence(io protocol.IO, field string) {
	present := true
	io.Bool(&present)
	if !present {
		io.InvalidValue(present, field, "expected presence bool to be true")
	}
}
