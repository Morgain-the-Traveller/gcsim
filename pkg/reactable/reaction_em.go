package reactable

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/glog"
	"github.com/genshinsim/gcsim/pkg/core/player/character"
)

// reactionEM is the character's EM for a reaction's damage, read at the reaction (not snapshot). In debug mode it logs
// "<abil> [Reaction EM]" with the EM and the stat mods that add to it, as a snapshot logs its mods, so the EM of a
// reaction can be traced to its buffs the way a hit's stats can; once for each further name in more (an attack of the
// reaction that is made from the same EM under another name, e.g. Swirl's AoE).
func (r *Reactable) reactionEM(char *character.CharWrapper, abil string, more ...string) float64 {
	em, mods := r.reactionEMDebug(char, abil)
	for _, a := range more {
		r.logReactionEM(char, a, em, mods)
	}
	return em
}

// reactionEMDebug is reactionEM that also gives the mods it logged (nil without debug), for an attack that is made again
// later from the same EM (Burning's ticks: logReactionEM at each).
func (r *Reactable) reactionEMDebug(char *character.CharWrapper, abil string) (float64, []any) {
	if !r.core.Flags.LogDebug {
		return char.Stat(attributes.EM), nil
	}
	em, mods := char.StatDebug(attributes.EM)
	r.logReactionEM(char, abil, em, mods)
	return em, mods
}

// logReactionEM logs a reaction's EM, read before, as "<abil> [Reaction EM]" (debug mode only).
func (r *Reactable) logReactionEM(char *character.CharWrapper, abil string, em float64, mods []any) {
	if !r.core.Flags.LogDebug {
		return
	}
	r.core.Log.NewEvent(abil+" [Reaction EM]", glog.LogPreDamageMod, char.Index()).
		Write("em", em).
		WriteBuildMsg(mods...)
}
