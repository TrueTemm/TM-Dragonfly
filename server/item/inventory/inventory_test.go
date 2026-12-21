package inventory_test

import (
	"testing"

	"github.com/df-mc/dragonfly/server/item"
	"github.com/df-mc/dragonfly/server/item/inventory"
)

func TestAddItemSkipsRejectedArmourSlots(t *testing.T) {
	armour := inventory.NewArmour(nil)
	boots := item.NewStack(item.Boots{Tier: item.ArmourTierIron{}}, 1)

	n, err := armour.Inventory().AddItem(boots)
	if n != 1 || err != nil {
		t.Fatalf("AddItem(boots) = (%d, %v), want (1, nil)", n, err)
	}
	for i, got := range armour.Slots() {
		if i == 3 && !got.Equal(boots) || i != 3 && !got.Empty() {
			t.Errorf("unexpected item in armour slot %d: %v", i, got)
		}
	}
}

func TestAddItemReportsPartialAddition(t *testing.T) {
	inv := inventory.New(3, nil)
	existing := item.NewStack(item.Coal{}, 62)
	if err := inv.SetItem(0, existing); err != nil {
		t.Fatal(err)
	}
	inv.SlotValidatorFunc(func(s item.Stack, slot int) bool {
		return slot == 1 || (slot == 0 && s.Count() <= existing.Count())
	})

	n, err := inv.AddItem(item.NewStack(item.Coal{}, 70))
	if n != 64 || err == nil {
		t.Errorf("AddItem(70 coal) = (%d, %v), want (64, non-nil error)", n, err)
	}
	want := []item.Stack{existing, item.NewStack(item.Coal{}, 64), {}}
	for i, got := range inv.Slots() {
		if !got.Equal(want[i]) {
			t.Errorf("slot %d = %v, want %v", i, got, want[i])
		}
	}
}

func TestAddItemReportsFullRejection(t *testing.T) {
	inv := inventory.New(1, nil)
	inv.SlotValidatorFunc(func(item.Stack, int) bool { return false })

	n, err := inv.AddItem(item.NewStack(item.Coal{}, 1))
	if n != 0 || err == nil {
		t.Errorf("AddItem(1 coal) = (%d, %v), want (0, non-nil error)", n, err)
	}
	if !inv.Empty() {
		t.Error("rejected item changed the inventory")
	}
}
