package reactable

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

// reactionEM is the character's EM for a reaction's damage, read at the reaction (not snapshot). In debug mode it logs
// "<abil> [Reaction EM]" with the EM and the stat mods that add to it, as a snapshot logs its mods, so the EM of a
// reaction can be traced to its buffs the way a hit's stats can.
func (r *Reactable) reactionEM(char *character.CharWrapper, abil string) float64 {
	if !r.core.Flags.LogDebug {
		return char.Stat(attributes.EM)
	}
	em, mods := char.StatDebug(attributes.EM)
	r.core.Log.NewEvent(abil+" [Reaction EM]", glog.LogPreDamageMod, char.Index()).
		Write("em", em).
		WriteBuildMsg(mods...)
	return em
}
