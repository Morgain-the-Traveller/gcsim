package core

import (
	"strconv"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/event"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// emitSpecialReactionContrib emits OnSpecialReactionContrib for one contributor of a Lunar or Stellar reaction. Its hooks change the
// contributor's snapshot directly (CRIT, EM, Base DMG Bonus …), which no mod log shows; in debug mode each hook that changed
// something is logged as "<abil> [Special Reaction Mod]" with its key and what it added, in the form of a mod log.
func (c *Core) emitSpecialReactionContrib(target any, ae *info.AttackEvent) {
	if !c.Flags.LogDebug {
		c.Events.Emit(event.OnSpecialReactionContrib, target, ae)
		return
	}
	var mods []any
	prev, prevInfo := ae.Snapshot.Stats, ae.Info
	c.Events.EmitEach(event.OnSpecialReactionContrib, func(key string) {
		var diff attributes.Stats
		changed := false
		for i := range diff {
			diff[i] = ae.Snapshot.Stats[i] - prev[i]
			changed = changed || diff[i] != 0
		}
		lines := attributes.PrettyPrintStatsSlice(diff[:])
		if d := ae.Info.BaseDmgBonus - prevInfo.BaseDmgBonus; d != 0 {
			lines = append(lines, "base_dmg_bonus: "+strconv.FormatFloat(d, 'f', -1, 64))
			changed = true
		}
		if d := ae.Info.FlatDmg - prevInfo.FlatDmg; d != 0 {
			lines = append(lines, "flat_dmg: "+strconv.FormatFloat(d, 'f', -1, 64))
			changed = true
		}
		if d := ae.Info.Elevation - prevInfo.Elevation; d != 0 {
			lines = append(lines, "elevation: "+strconv.FormatFloat(d, 'f', -1, 64))
			changed = true
		}
		if changed {
			mods = append(mods, key, append([]string{"status: added"}, lines...))
		}
		prev, prevInfo = ae.Snapshot.Stats, ae.Info
	}, target, ae)
	if len(mods) > 0 {
		c.Log.NewEvent(ae.Info.Abil+" [Special Reaction Mod]", glog.LogPreDamageMod, ae.Info.ActorIndex).
			WriteBuildMsg(mods...)
	}
}
