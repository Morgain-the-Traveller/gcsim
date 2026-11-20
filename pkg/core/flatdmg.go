package core

import (
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// FlatDmgPart returns val, a part of ai's flat damage that a kit's, weapon's or set's code computes (a passive's share of EM, a
// burst's talent value × Max HP read when the attack is made, a hook's addition …), so a call can sit where the part is added. In
// debug mode a part other than 0 is logged as "<abil> [Flat DMG]" for the attack's character, with its key, its value and the
// factors it is made of (name, value pairs), so the flat damage of a hit can be traced part by part the way its stats can.
// It only logs: it reads no stat, so the factors must be the values the caller already computed.
func (c *Core) FlatDmgPart(ai *info.AttackInfo, key string, val float64, factors ...any) float64 {
	if val != 0 && c.Flags.LogDebug {
		c.Log.NewEvent(ai.Abil+" [Flat DMG]", glog.LogPreDamageMod, ai.ActorIndex).
			Write("key", key).
			Write("flat_dmg", val).
			WriteBuildMsg(factors...)
	}
	return val
}
