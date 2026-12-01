package engine

import "github.com/grafana/sobek"

// handleInsertedFrame schedules the load event an iframe fires after it is
// connected. The frame's browsing context is inert in MOB3, but pages wait for
// the event before continuing; a test harness may reset storage in a sandbox
// frame and only start its suite from the nested load callbacks.
func (j *jsRuntime) handleInsertedFrame(n *Node) {
	if j == nil || n == nil {
		return
	}
	stack := []*Node{n}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if cur.Tag == "iframe" && isConnected(cur) {
			j.scheduleFrameLoad(cur)
		}
		stack = append(stack, cur.Children...)
	}
}

func (j *jsRuntime) scheduleFrameLoad(n *Node) {
	fn := j.vm.ToValue(func(sobek.FunctionCall) sobek.Value {
		j.fireFrameLoad(n)
		return sobek.Undefined()
	})
	j.setTimer(sobek.FunctionCall{Arguments: []sobek.Value{fn, j.vm.ToValue(0)}}, false)
}

// fireFrameLoad calls the frame's own load listeners. Frame load events do not
// bubble, so document and window handlers do not receive them.
func (j *jsRuntime) fireFrameLoad(n *Node) {
	if j == nil || j.stopped || n == nil || !isConnected(n) {
		return
	}
	ev := &jsEvent{typ: "load", target: j.wrap(n)}
	evObj := j.eventObject(ev)
	if m := j.nodeListeners[n]; m != nil {
		j.callList(m, "load", j.wrap(n), evObj, ev)
	}
	if m := j.propListeners[n]; m != nil {
		if l, ok := m["load"]; ok {
			j.call(l.call, j.wrap(n), evObj)
		}
	}
}
