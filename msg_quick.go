package happy

import (
	"github.com/cnlisea/happy/pmgr/player"
	"github.com/cnlisea/happy/vote"
	"time"
)

func (h *_Happy) MsgQuickHandler(userKey interface{}, ext map[string]any) {
	if h.curRound > 0 {
		return
	}

	if h.quickVote == nil || h.quickVote.End() {
		if h.curRound > 0 {
			return
		}

		gamePlayerLen := h.pMgr.Len(func(p *player.Player) bool {
			return !p.View()
		})
		if gamePlayerLen == h.game.PlayerMaxNum() {
			return
		}

		if !h.game.Quick(gamePlayerLen) {
			return
		}
	}

	if h.pMgr.Get(userKey) == nil {
		return
	}

	if h.quickVote == nil {
		var (
			gamePlayerLen = h.pMgr.Len(func(p *player.Player) bool {
				return !p.View()
			})
			minNum = gamePlayerLen
		)
		if h.plugin != nil && h.plugin.QuickMinAgreeNum != nil {
			if minNum = h.plugin.QuickMinAgreeNum(gamePlayerLen); minNum <= 0 {
				minNum = gamePlayerLen
			}
		}
		h.quickVote = vote.New(minNum, gamePlayerLen)
		var pass bool
		if h.plugin != nil && h.plugin.QuickDeadlinePass != nil {
			pass = h.plugin.QuickDeadlinePass(h.extend)
		}
		h.quickVote.Deadline(h.delay, h.game.QuickTs(), pass, true)
		h.quickVote.CallbackPass(func(deadline bool, ts int64) {
			if h.event != nil && h.event.QuickPass != nil {
				var op = make(map[interface{}]bool, h.quickVote.Num())
				h.quickVote.Range(func(key interface{}, o bool) bool {
					op[key] = o
					return true
				})
				h.event.QuickPass(h, ts, deadline, h.pMgr, op, h.extend)
			}
			h.RoundBegin(false, true)
		})
		h.quickVote.CallbackFail(func(deadline bool, ts int64) {
			if h.event != nil && h.event.QuickFail != nil {
				var op = make(map[interface{}]bool, h.quickVote.Num())
				h.quickVote.Range(func(key interface{}, o bool) bool {
					op[key] = o
					return true
				})
				h.event.QuickFail(h, ts, deadline, h.pMgr, op, h.extend)
			}
		})
		h.quickVote.CallbackAdd(func(ts time.Duration, deadlineTs int64, pass, fail bool, key interface{}, agree bool, ext map[string]any) {
			if h.event == nil || (agree && h.event.QuickAgree == nil) || (!agree && h.event.QuickReject == nil) {
				return
			}
			var op = make(map[interface{}]bool, h.quickVote.Num())
			h.quickVote.Range(func(key interface{}, o bool) bool {
				op[key] = o
				return true
			})
			switch agree {
			case true:
				h.event.QuickAgree(h, ts, deadlineTs, pass, fail, userKey, h.pMgr, op, h.CopyExtend(ext))
			default:
				h.event.QuickReject(h, ts, deadlineTs, pass, fail, userKey, h.pMgr, op, h.CopyExtend(ext))
			}
		})
	}

	if h.quickVote.End() {
		h.quickVote.Reset()
	}
	h.quickVote.Add(userKey, true, ext)
}
