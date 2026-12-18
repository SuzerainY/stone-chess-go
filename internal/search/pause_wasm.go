//go:build js && wasm

package search

import (
	"syscall/js"
	"time"
)

const pauseEvery = 16 * time.Millisecond

type pauser struct {
	post    js.Value
	with    js.Value
	resumed chan struct{}
	last    time.Time
}

func newPauser() pauser {
	resumed := make(chan struct{}, 1)
	wake := js.FuncOf(func(js.Value, []js.Value) any {
		select {
		case resumed <- struct{}{}:
		default:
		}
		return nil
	})
	post, with := wakeUp(wake)
	return pauser{post: post, with: with, resumed: resumed, last: time.Now()}
}

func wakeUp(wake js.Func) (js.Value, js.Value) {
	global := js.Global()
	if immediate := global.Get("setImmediate"); immediate.Type() == js.TypeFunction {
		return immediate, wake.Value
	}
	channel := global.Get("MessageChannel").New()
	channel.Get("port1").Set("onmessage", wake)
	port := channel.Get("port2")
	return port.Get("postMessage").Call("bind", port), js.Null()
}

func (p *pauser) poll() {
	if time.Since(p.last) < pauseEvery {
		return
	}
	p.post.Invoke(p.with)
	<-p.resumed
	p.last = time.Now()
}
