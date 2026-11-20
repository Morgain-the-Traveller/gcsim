package aino

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

func (c *char) a1BurstEnhance() (int, float64, attacks.ICDGroup, attacks.ICDTag) {
	if c.Base.Ascension < 1 || c.Core.Player.GetMoonsignLevel() < 2 {
		return 1.5 * 60, 1, attacks.ICDGroupDefault, attacks.ICDTagElementalBurst
	}
	return 0.7 * 60, 4, attacks.ICDGroupAinoBurstMoonHit, attacks.ICDTagAinoBurstMoonHit
}

func (c *char) a4Dmg(ai *info.AttackInfo) float64 {
	if c.Base.Ascension < 4 {
		return 0
	}
	em := c.Stat(attributes.EM)
	return c.FlatDmgPart(ai, "aino-a4", em*0.5, "em", em, "em_mult", 0.5)
}
