package main

import (
	"slices"
	"strings"

	"rakion/internal/rkassets"
)

// A set is a shortcut over the regular wardrobe, not another saved slot.
type costumeSet struct {
	name   string
	body   string
	pieces rkassets.ArmorSet
}

func costumeSets(class *playerClass, catalog rkassets.Wardrobe) []costumeSet {
	slots := catalog[class.id]
	var holiday, regular []costumeSet
	// The base body is selected by clearing the body slot; its three
	// matching base attachments are the catalog's local -1 entries.
	bodies := append(slices.Clone(slots[rkassets.BodyArmor]), rkassets.ArmorItem{})
	for _, body := range bodies {
		set := costumeSet{name: strings.TrimSuffix(body.Name, " Armor"), body: body.Model}
		family := body.ID % 100
		if body.ID == 0 {
			set.name, set.body, family = "Inicial", class.body(), -1
		}
		set.pieces[rkassets.BodyArmor] = body
		// In items.dat the four armor IDs share the final two digits.
		// This keeps the tints distinct even if two bodies share a mesh.
		for _, slot := range []int{rkassets.Helmet, rkassets.Shoulders, rkassets.Bracers} {
			for _, piece := range slots[slot] {
				if piece.ID%100 == family {
					set.pieces[slot] = piece
					break
				}
			}
		}
		if set.pieces[rkassets.Helmet].ID == 0 || set.pieces[rkassets.Shoulders].ID == 0 || set.pieces[rkassets.Bracers].ID == 0 {
			continue
		}
		// Weapon numbering differs from armor numbering. Match the named
		// family, not the model folder or suffix of the item ID.
		for slot := rkassets.PrimarySkin; slot <= rkassets.SecondarySkin; slot++ {
			for _, weapon := range slots[slot] {
				if strings.EqualFold(weaponFamily(weapon.Name), set.name) {
					set.pieces[slot] = weapon
					break
				}
			}
		}
		if set.name == "Santa" || set.name == "Rudolf" {
			holiday = append(holiday, set)
		} else {
			regular = append(regular, set)
		}
	}
	return append(holiday, regular...)
}

func weaponFamily(name string) string {
	at := strings.LastIndexByte(name, ' ')
	if at >= 0 {
		switch strings.ToLower(name[at+1:]) {
		case "sword", "dagger", "bow", "stick", "cane", "axe", "hammer", "stars":
			return name[:at]
		}
	}
	return name
}

func (set costumeSet) outfit(equipped rkassets.ArmorSet) rkassets.ArmorSet {
	style := set.pieces
	for slot := rkassets.PrimarySkin; slot <= rkassets.SecondarySkin; slot++ {
		if style[slot].ID == 0 {
			style[slot] = equipped[slot]
		}
	}
	return style
}

func (set costumeSet) equipped(s *scene) bool {
	if s.smc != set.body {
		return false
	}
	for slot, item := range set.outfit(s.actor.style) {
		if item.ID != s.actor.style[slot].ID {
			return false
		}
	}
	return true
}
