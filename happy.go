package happy

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/cnlisea/happy/auto"
	"github.com/cnlisea/happy/delay"
	"github.com/cnlisea/happy/heartbeat"
	"github.com/cnlisea/happy/log"
	"github.com/cnlisea/happy/pmgr"
	"github.com/cnlisea/happy/pmgr/player"
	"github.com/cnlisea/happy/proxy"
	"github.com/cnlisea/happy/vote"
)

type Happy interface {
	Context() context.Context
	Init() error
	Resume(begin bool, curRound uint32, pMgr *pmgr.PMgr)
	Run(resume bool)
	Cost(mode CostMode)
	Event(e *Event)
	Heartbeat(interval time.Duration) error
	Msg(msg *proxy.Msg)
	MsgByUser(f func(userKey interface{}, data interface{}, delay proxy.Delay, begin bool, curRound, maxRound uint32, pMgr *pmgr.PMgr, extend map[string]interface{}))
	Owner(userKey interface{})
	PlayerMsg(msg proxy.PlayerMsg)
	Plugin(p *Plugin)
	RoundBeginPolicy(policy RoundBeginPolicy)
	LogSetting(path string, level log.Level, callerSkip int) error
	Log() *log.Logger
}

type _Happy struct {
	ctx              context.Context
	delay            *delay.Delay
	heartbeat        *heartbeat.Heartbeat
	pMgr             *pmgr.PMgr
	event            *Event
	plugin           *Plugin
	costMode         CostMode
	auto             *auto.Auto
	disbandVote      *vote.Vote
	quickVote        *vote.Vote
	msgChan          chan *proxy.Msg
	byUserHandler    func(userKey interface{}, data interface{}, delay proxy.Delay, begin bool, curRound, maxRound uint32, pMgr *pmgr.PMgr, extend map[string]interface{})
	playerMsg        proxy.PlayerMsg
	roundBeginPolicy RoundBeginPolicy
	ownerUserKey     interface{}
	game             proxy.Game
	begin            bool
	curRound         uint32
	extend           map[string]interface{}
	log              *log.Logger
}

func New(ctx context.Context, game proxy.Game, extend map[string]interface{}) Happy {
	if ctx == nil {
		ctx = context.Background()
	}
	return &_Happy{
		ctx:     ctx,
		delay:   delay.New(),
		pMgr:    pmgr.New(),
		msgChan: make(chan *proxy.Msg, 100),
		game:    game,
		extend:  extend,
	}
}

func (h *_Happy) Context() context.Context {
	return h.ctx
}

func (h *_Happy) Resume(begin bool, curRound uint32, pMgr *pmgr.PMgr) {
	h.begin = begin
	h.curRound = curRound
	h.pMgr = pMgr
}

func (h *_Happy) Init() error {
	h.auto = auto.New(h.delay, func(op bool) time.Duration {
		a := h.game.Auto(h.begin)
		if a == nil {
			return 0
		}

		ts := a.AutoTs
		if op {
			ts = a.OpTs
		}
		return ts
	})
	h.auto.Callback(&auto.Callback{
		ReadyAuto: func(key interface{}, ts time.Duration, deadlineTs int64) {
			p := h.pMgr.Get(key)
			if p == nil {
				return
			}
			if p.Auto() {
				return
			}

			p.SetAutoReady(ts, deadlineTs, nil)
			h.log.Debug("auto callback ready auto",
				log.String("key", fmt.Sprintln(key)),
				log.Int64("ts", int64(ts)),
				log.Int64("deadline_ts", deadlineTs))
		},
		ReadyOp: func(key interface{}, ts time.Duration, deadlineTs int64) {
			p := h.pMgr.Get(key)
			if p == nil {
				return
			}

			if !p.Auto() || !p.Op() {
				return
			}

			p.SetAutoOpReady(ts, deadlineTs, nil)
			h.log.Debug("auto callback ready op",
				log.String("key", fmt.Sprintln(key)),
				log.Int64("ts", int64(ts)),
				log.Int64("deadline_ts", deadlineTs))
		},
		Auto: func(ts int64, key interface{}) {
			p := h.pMgr.Get(key)
			if p == nil {
				return
			}

			if p.Auto() {
				return
			}

			p.SetAutoReady(0, 0, nil)
			p.SetAutoTs(ts, nil)
			p.SetAuto(true, nil)
			h.log.Debug("auto callback auto",
				log.String("key", fmt.Sprintln(key)),
				log.Int64("ts", int64(ts)))
		},
		Op: func(ts int64, key interface{}) {
			p := h.pMgr.Get(key)
			if p == nil {
				return
			}

			if !p.Auto() || !p.Op() {
				return
			}

			p.SetAutoOpReady(0, 0, nil)
			p.SetAutoOp(ts, nil)
			h.game.PlayerAuto(h.begin, key)
			p.SetOp(false, nil)
			h.log.Debug("auto callback op",
				log.String("key", fmt.Sprintln(key)),
				log.Int64("ts", int64(ts)))
		},
	})

	if h.pMgr == nil {
		h.pMgr = pmgr.New()
	}
	h.pMgr.Watch(pmgr.WatchKindLine, func(key interface{}, p *player.Player, ext map[string]any) {
		if h.event != nil && h.event.PlayerLine != nil {
			h.event.PlayerLine(h, key, h.pMgr, h.CopyExtend(ext))
		}

		// 玩家踢出
		h.PlayerKickOut(key, ext)
	})
	h.pMgr.Watch(pmgr.WatchKindReady, func(key interface{}, p *player.Player, ext map[string]any) {
		if h.event != nil && h.event.PlayerReady != nil {
			h.event.PlayerReady(h, h.begin, key, h.pMgr, h.CopyExtend(ext))
		}
	})
	h.pMgr.Watch(pmgr.WatchKindOp, func(key interface{}, p *player.Player, ext map[string]any) {
		h.AutoPlayerDel(key)
		if p.Op() {
			h.AutoPlayer(key)
		}
		if h.event != nil && h.event.PlayerOp != nil {
			h.event.PlayerOp(h, h.begin, key, h.pMgr, h.CopyExtend(ext))
		}
	})
	h.pMgr.Watch(pmgr.WatchKindAuto, func(key interface{}, p *player.Player, ext map[string]any) {
		h.AutoPlayerDel(key)
		if p.Op() {
			h.AutoPlayer(key)
		}
		if h.event != nil && h.event.PlayerAuto != nil {
			h.event.PlayerAuto(h, h.begin, key, h.pMgr, h.CopyExtend(ext))
		}
	})
	h.pMgr.Watch(pmgr.WatchKindAutoOp, func(key interface{}, p *player.Player, ext map[string]any) {
		if h.event != nil && h.event.PlayerAutoOp != nil {
			h.event.PlayerAutoOp(h, h.begin, key, h.pMgr, ext)
		}
	})
	h.pMgr.Watch(pmgr.WatchKindAutoReady, func(key interface{}, p *player.Player, ext map[string]any) {
		if h.event != nil && h.event.PlayerAutoReady != nil {
			ts, deadline := p.AutoReady()
			h.event.PlayerAutoReady(h, h.begin, key, h.pMgr, false, ts, deadline, ext)
		}
	})
	h.pMgr.Watch(pmgr.WatchKindAutoOpReady, func(key interface{}, p *player.Player, ext map[string]any) {
		if h.event != nil && h.event.PlayerAutoReady != nil {
			ts, deadline := p.AutoOpReady()
			h.event.PlayerAutoReady(h, h.begin, key, h.pMgr, true, ts, deadline, ext)
		}
	})
	h.pMgr.Watch(pmgr.WatchKindScore, func(key interface{}, p *player.Player, ext map[string]any) {
		if h.event != nil && h.event.PlayerScore != nil {
			h.event.PlayerScore(h, key, h.pMgr, h.CopyExtend(ext))
		}
	})
	h.pMgr.Watch(pmgr.WatchKindSite, func(key interface{}, p *player.Player, ext map[string]any) {
		if h.event != nil && h.event.PlayerSite != nil {
			h.event.PlayerSite(h, key, h.pMgr, h.CopyExtend(ext))
		}
	})

	if h.log == nil {
		if err := h.LogSetting("", log.LevelDebug, 0); err != nil {
			return err
		}
	}
	return h.game.Init(h.ctx, h, h.pMgr, h.playerMsg, h.log)
}

func (h *_Happy) Run(resume bool) {
	defer func() {
		err := recover()
		switch err {
		case nil:
		case PanicDoneExit:
			h.log.Info("done exit")
		default:
			var buf = make([]byte, 4096)
			n := runtime.Stack(buf, false)
			buf = buf[:n]
			h.log.Err("run fail",
				log.Bool("resume", resume),
				log.String("err", fmt.Sprintln(err)),
				log.ByteString("stack", buf))
		}
	}()

	if resume {
		time.Sleep(200 * time.Millisecond)
		if h.playerMsg != nil {
			userKeys := make([]interface{}, 0, h.pMgr.Len())
			h.pMgr.Range(func(key interface{}, p *player.Player) bool {
				userKeys = append(userKeys, key)
				return true
			})
			h.playerMsg.ReConn(h.ctx, userKeys)
		}
		if h.begin {
			h.begin = false
			h.curRound--
			h.RoundBegin(true, false)
		}
	}
	h.Loop()
}

func (h *_Happy) Loop() {
	var msg *proxy.Msg
Loop:
	for {
		if h.msgChan == nil {
			break Loop
		}

		select {
		case msg = <-h.msgChan:
			if msg == nil {
				continue
			}
			h.MsgHandler(msg, h.PanicLoop)
		case <-h.delay.Done():
			h.delay.Handler(h.PanicLoop)
		case <-h.ctx.Done():
			h.Finish(true, false, nil)
		}
	}
}
