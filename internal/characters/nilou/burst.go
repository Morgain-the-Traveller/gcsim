package nilou

import (
	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

var burstFrames []int

const (
	lingeringAeonStatus = "lingeringaeon"

	burstHitmark     = 91
	burstAeonHitmark = 121
)

func init() {
	burstFrames = frames.InitAbilSlice(110) // Q -> Dash
	burstFrames[action.ActionAttack] = 108
	burstFrames[action.ActionSkill] = 108
	burstFrames[action.ActionJump] = 109
	burstFrames[action.ActionSwap] = 107
}

func (c *char) Burst(p map[string]int) (action.Info, error) {
	hp := c.MaxHP()
	ai := info.AttackInfo{
		ActorIndex: c.Index(),
		Abil:       "Dance of Abzendegi: Distant Dreams, Listening Spring",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Hydro,
		Durability: 25,
		FlatDmg:    hp * burst[c.TalentLvlBurst()],
	}
	c.FlatDmgPart(&ai, "nilou-burst", ai.FlatDmg, "hp", hp, "hp_mult", burst[c.TalentLvlBurst()])

	c.Core.QueueAttack(
		ai,
		combat.NewCircleHitOnTarget(c.Core.Combat.Player(), nil, 3),
		burstHitmark,
		burstHitmark,
		c.LingeringAeon,
	)

	c.ConsumeEnergy(4)
	c.SetCD(action.ActionBurst, 18*60)

	return action.Info{
		Frames:          frames.NewAbilFunc(burstFrames),
		AnimationLength: burstFrames[action.InvalidAction],
		CanQueueAfter:   burstFrames[action.ActionSwap], // earliest cancel
		State:           action.BurstState,
	}, nil
}

func (c *char) LingeringAeon(a info.AttackCB) {
	t, ok := a.Target.(*enemy.Enemy)
	if !ok {
		return
	}
	t.AddStatus(lingeringAeonStatus, burstAeonHitmark, false)

	t.QueueEnemyTask(func() {
		hp := c.MaxHP()
		ai := info.AttackInfo{
			ActorIndex: c.Index(),
			Abil:       "Lingering Aeon",
			AttackTag:  attacks.AttackTagElementalBurst,
			ICDTag:     attacks.ICDTagNone,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Hydro,
			Durability: 25,
			FlatDmg:    hp * burstAeon[c.TalentLvlBurst()],
		}
		c.FlatDmgPart(&ai, "nilou-lingering-aeon", ai.FlatDmg, "hp", hp, "hp_mult", burstAeon[c.TalentLvlBurst()])
		c.Core.QueueAttack(
			ai,
			combat.NewSingleTargetHit(t.Key()),
			0,
			0,
		)
	}, burstAeonHitmark)
}
