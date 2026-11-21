package core

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// SnapshotMod returns val, an amount a kit's, weapon's or set's code adds to stat s of ai's snapshot after the snapshot is
// taken (a CRIT bonus for one hit, a DMG% bonus on a charged shot …), so a call can sit where it is added; such an amount is in
// no mod list. In debug mode an amount other than 0 is logged as "<abil> [Snapshot Mod]" for the attack's character: key with
// ["status: added", "<stat>: <val>"] as a snapshot logs its mods, then the factors (name, value pairs). Code that sets a stat
// to a value logs the change (new - old). It only logs: it reads no stat.
func (c *Core) SnapshotMod(ai *info.AttackInfo, key string, s attributes.Stat, val float64, factors ...any) float64 {
	if val != 0 && c.Flags.LogDebug {
		amt := make([]float64, attributes.EndStatType)
		amt[s] = val
		c.Log.NewEvent(ai.Abil+" [Snapshot Mod]", glog.LogPreDamageMod, ai.ActorIndex).
			Write(key, append([]string{"status: added"}, attributes.PrettyPrintStatsSlice(amt)...)).
			WriteBuildMsg(factors...)
	}
	return val
}
