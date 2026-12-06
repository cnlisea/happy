package happy

import (
	"github.com/cnlisea/happy/pmgr/player"
)

type RoundBeginPolicy int

const (
	RoundBeginPolicyAllPlayerReady RoundBeginPolicy = iota // 所有玩家准备
	RoundBeginPolicyFullPlayer                             // 满员
)

func (h *_Happy) RoundBeginPolicy(policy RoundBeginPolicy) {
	h.roundBeginPolicy = policy
}

func (h *_Happy) RoundBegin(resume bool, quick bool) {
	if h.begin {
		return
	}

	h.begin = true
	h.pMgr.Range(func(key interface{}, p *player.Player) bool {
		p.SetReady(false, nil)
		return true
	})

	// clean player kick out
	if h.curRound == 0 {
		h.PlayerKickOutClean()
	}
	h.curRound++

	if h.event != nil && h.event.RoundBegin != nil {
		h.event.RoundBegin(h, h.curRound, h.game.RoundNum(), h.pMgr, h.extend)
	}
	if !resume &&
		((h.curRound == 1 && h.costMode == CostModeFirstRoundBegin) || h.costMode == CostModeRoundBegin) {
		if h.event != nil && h.event.Cost != nil {
			h.event.Cost(h, h.costMode, false, h.pMgr, h.extend)
		}
	}
	h.game.Begin(quick, h.curRound, h.game.RoundNum())
}

func (h *_Happy) RoundEnd() {
	if !h.begin {
		return
	}

	h.begin = false
	if h.event != nil && h.event.RoundEnd != nil {
		h.event.RoundEnd(h, h.curRound, h.game.RoundNum(), h.pMgr, h.extend)
	}

	if (h.curRound == 1 && h.costMode == CostModeFirstRoundEnd) || h.costMode == CostModeRoundEnd {
		if h.event != nil && h.event.Cost != nil {
			h.event.Cost(h, h.costMode, false, h.pMgr, h.extend)
		}
	}
	h.game.End(h.curRound, h.game.RoundNum())

	if h.curRound == h.game.RoundNum() {
		h.Finish(false, false, nil)
	}
}
