package happy

import (
	"errors"
	"fmt"
	"github.com/cnlisea/happy/log"
	"runtime"
)

var (
	PanicDoneExit = errors.New("done exit")
	PanicGameEnd  = errors.New("game end")
)

func (h *_Happy) PanicLoop(err any) {
	switch err {
	case nil:
	case PanicGameEnd:
		h.RoundEnd()
	case PanicDoneExit:
		panic(err)
	default:
		var buf = make([]byte, 4096)
		n := runtime.Stack(buf, false)
		buf = buf[:n]
		h.log.Err("panic loop",
			log.String("err", fmt.Sprintln(err)),
			log.ByteString("stack", buf))
	}
}
