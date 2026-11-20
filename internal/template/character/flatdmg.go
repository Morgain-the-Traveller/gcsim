package character

import (
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// FlatDmgPart returns val, a part of ai's flat damage that the character's code computes, and logs it in debug mode
// (core.FlatDmgPart: "<abil> [Flat DMG]" with key, flat_dmg and the factors as name, value pairs).
func (c *Character) FlatDmgPart(ai *info.AttackInfo, key string, val float64, factors ...any) float64 {
	return c.Core.FlatDmgPart(ai, key, val, factors...)
}
