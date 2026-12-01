package delay

func (d *Delay) Handler(panicCb func(err any)) {
	var lastDelayTs int64
	d.QueueRangeDel(func(u *Unit) (bool, bool) {
		if lastDelayTs != 0 && u.CallTs-lastDelayTs > 1 {
			return false, false
		}

		if u.F != nil {
			d.HandlerFun(u.CallTs, u.Arg, u.F, panicCb)
		}
		lastDelayTs = u.CallTs
		return true, true
	})
}

func (d *Delay) HandlerFun(ts int64, arg any, f func(ts int64, arg interface{}), panicCb func(err any)) {
	defer func() {
		panicCb(recover())
	}()

	f(ts, arg)
}
