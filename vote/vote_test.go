package vote

import (
	"testing"
	"time"

	"github.com/cnlisea/happy/delay"
)

func TestVote_FullAgree(t *testing.T) {
	v := New(2, 2)
	v.CallbackPass(func(deadline bool, ts int64) {
		t.Log("vote pass")
	})
	v.CallbackFail(func(deadline bool, ts int64) {
		t.Log("vote fail")
	})

	v.Add(1, true, nil)
	t.Log("vote 1")
	v.Add(2, true, nil)
	t.Log("vote 2")
}

func TestVote_OneFail(t *testing.T) {
	v := New(2, 2)
	v.CallbackPass(func(deadline bool, ts int64) {
		t.Log("vote pass")
	})
	v.CallbackFail(func(deadline bool, ts int64) {
		t.Log("vote fail")
	})

	v.Add(1, false, nil)
	t.Log("vote 1")
}

func TestVote_ManyAgree(t *testing.T) {
	v := New(2, 3)
	v.CallbackPass(func(deadline bool, ts int64) {
		t.Log("vote pass")
	})
	v.CallbackFail(func(deadline bool, ts int64) {
		t.Log("vote fail")
	})

	v.Add(1, true, nil)
	t.Log("vote 1")
	v.Add(2, true, nil)
	t.Log("vote 2")
	v.Add(3, true, nil)
	t.Log("vote 3")
}

func TestVote_FullEnd(t *testing.T) {
	v := New(2, 3)
	v.CallbackPass(func(deadline bool, ts int64) {
		t.Log("vote pass")
	})
	v.CallbackFail(func(deadline bool, ts int64) {
		t.Log("vote fail")
	})
	v.FullEnd()

	v.Add(1, true, nil)
	t.Log("vote 1")
	v.Add(2, true, nil)
	t.Log("vote 2")
	v.Add(3, false, nil)
	t.Log("vote 3")
}

func TestVote_Deadline(t *testing.T) {
	v := New(2, 3)
	v.CallbackPass(func(deadline bool, ts int64) {
		t.Log("vote pass")
	})
	v.CallbackFail(func(deadline bool, ts int64) {
		t.Log("vote fail")
	})
	delayInstance := delay.New()
	v.Deadline(delayInstance, 3*time.Second, false, false)
	time.Sleep(3 * time.Second)
	select {
	case <-delayInstance.Done():
		delayInstance.Handler(func(err any) {

		})
	default:
	}

	v.Add(1, true, nil)
	t.Log("vote 1")
	v.Add(2, true, nil)
	t.Log("vote 2")
	v.Add(3, false, nil)
	t.Log("vote 3")
}

func TestVote_DeadlinePass(t *testing.T) {
	v := New(2, 3)
	v.CallbackPass(func(deadline bool, ts int64) {
		t.Log("vote pass")
	})
	v.CallbackFail(func(deadline bool, ts int64) {
		t.Log("vote fail")
	})
	v.CallbackAdd(func(ts time.Duration, deadlineTs int64, pass, fail bool, key interface{}, agree bool, ext map[string]any) {
		t.Log(ts, deadlineTs, pass, fail, key, agree, ext)
	})
	delayInstance := delay.New()
	v.Deadline(delayInstance, time.Second, true, false)

	go func() {
		v.Add(1, true, nil)
		t.Log("vote 1")
		v.Add(2, true, nil)
		t.Log("vote 2")
		v.Add(3, false, nil)
		t.Log("vote 3")
	}()

	time.Sleep(time.Second)
	select {
	case <-delayInstance.Done():
		delayInstance.Handler(func(err any) {

		})
	default:
	}

}

func TestVote_DeadlineFirst(t *testing.T) {
	v := New(2, 3)
	v.CallbackPass(func(deadline bool, ts int64) {
		t.Log("vote pass")
	})
	v.CallbackFail(func(deadline bool, ts int64) {
		t.Log("vote fail")
	})
	delayInstance := delay.New()
	v.Deadline(delayInstance, time.Second, false, true)

	v.Add(1, true, nil)
	t.Log("vote 1")
	time.Sleep(time.Second)
	select {
	case <-delayInstance.Done():
		delayInstance.Handler(func(err any) {

		})
	default:
	}
	v.Add(2, true, nil)
	t.Log("vote 2")
	v.Add(3, false, nil)
	t.Log("vote 3")
}
