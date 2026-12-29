package main

import (
	"fmt"
	"slices"
	"strings"

	"rakion/internal/rkassets"
)

var chestFilters = [...]string{"Todo", "Sin equipar", "En uso", "Mi clase"}

type gearChest struct {
	catalog       map[int]rkassets.GearItem
	used          map[gearCopy][]int
	rows          []gearCopy
	filter, index int
	repeat        menuRepeat
	pending       *inventoryTrade
	notice        string
}

func (m *gearMarket) openChest(s *scene) error {
	a, err := s.openArmory()
	if err != nil {
		return err
	}
	used, err := a.bag.wearers(s.progressDir)
	if err != nil {
		return err
	}
	c := &gearChest{catalog: make(map[int]rkassets.GearItem), used: used}
	for _, item := range a.catalog {
		c.catalog[item.ID] = item
	}
	if m.chest != nil {
		c.filter, c.index = m.chest.filter, m.chest.index
	}
	m.armory, m.chest, m.confirm, m.notice = a, c, 0, ""
	c.list(a, c.filter)
	return nil
}

func (c *gearChest) list(a *armory, filter int) {
	if filter != c.filter {
		c.index = 0
	}
	c.filter, c.notice, c.pending = filter, "", nil
	c.rows = c.rows[:0]
	for v := range a.bag.purchases {
		worn := len(c.used[v]) > 0
		if c.catalog[v.ID].ID == 0 || filter == 1 && worn || filter == 2 && !worn || filter == 3 && a.byID[v.ID].ID == 0 {
			continue
		}
		c.rows = append(c.rows, v)
	}
	slices.SortFunc(c.rows, func(x, y gearCopy) int { return a.bag.purchases[y].number - a.bag.purchases[x].number })
	c.index = min(c.index, max(0, len(c.rows)-1))
}

func (c *gearChest) selected() gearCopy {
	if len(c.rows) == 0 {
		return gearCopy{}
	}
	return c.rows[c.index]
}

func (c *gearChest) selectRow(i int) {
	if c.pending != nil || len(c.rows) == 0 {
		return
	}
	c.index, c.notice = cycleIndex(0, i, len(c.rows)), ""
}

func (c *gearChest) page(delta int) {
	pages := (len(c.rows) + gearPageSize - 1) / gearPageSize
	if pages > 1 {
		c.selectRow(gearPageSize * cycleIndex(c.index/gearPageSize, delta, pages))
	}
}

func (c *gearChest) equippedBy(v gearCopy) string {
	var labels []string
	for _, n := range c.used[v] {
		labels = append(labels, classes[n].label)
	}
	return strings.Join(labels, ", ")
}

func (m *gearMarket) showChestItem() {
	c := m.chest
	v := c.selected()
	if v.ID == 0 || c.pending != nil {
		return
	}
	item := m.byID[v.ID]
	if item.ID == 0 {
		c.notice = "Cambia de clase en la sala para usar esta pieza."
		return
	}
	slot := item.Slot
	// A ring already in use opens on its own slot. A spare opens on the
	// first free slot (or on a different ring to replace).
	if slot == rkassets.Ring {
		for i := rkassets.Ring; i < len(m.worn); i++ {
			if m.wornCopy(m.worn, i) == v {
				slot = i
				break
			}
			if m.worn[i] == 0 && m.worn[slot] != 0 {
				slot = i
			} else if m.worn[slot] == v.ID && m.worn[i] != v.ID {
				slot = i
			}
		}
	}
	m.focusSlot(slot)
	m.selectOffer(slices.IndexFunc(m.offers(), func(o rkassets.GearItem) bool { return o.ID == v.ID }))
	m.chest = nil
}

func (c *gearChest) requestSale(bag *playerInventory) {
	v := c.selected()
	if v.ID == 0 || c.pending != nil {
		return
	}
	if len(c.used[v]) > 0 {
		c.notice = "Quita la pieza de los héroes que la usan antes de venderla."
		return
	}
	tx := bag.sale(v)
	if err := bag.checkSale(tx); err != nil {
		c.notice = err.Error()
		return
	}
	c.pending, c.notice = &tx, ""
}

func (m *gearMarket) confirmSale(s *scene) {
	c := m.chest
	if c.pending == nil {
		return
	}
	tx := *c.pending
	c.pending = nil
	next, err := tradeInventory(s.progressDir, tx)
	if err == nil {
		m.bag = next
	}
	if reload := m.openChest(s); reload != nil {
		m.chest = nil
		m.notice = "Vuelve a abrir la armería."
		if err == nil {
			m.notice = "Venta guardada. " + m.notice
		}
		return
	}
	if err != nil {
		m.chest.notice = err.Error()
		return
	}
	m.chest.notice = fmt.Sprintf("Venta guardada   ·   +%d de oro", -tx.Gold)
}
