package browser

// A browser step has two parts. Find the right control, then carry out or verify the approved
// action. A hidden, covered or ambiguous button is unsafe to press.
// See https://chromedevtools.github.io/devtools-protocol/

import (
	"encoding/json"
	"time"
)

// inspectElement checks a control using the browser’s own view of the page. For example, the
// same test identifier on two buttons makes the intended choice unclear.
// Run only this fixed function in an isolated world. The page cannot override
// its DOM prototypes. Selectors and test values arrive as CDP data arguments.
const inspectElement = `function (id, action, value, phase, approvedURL) {
  if (location.href !== approvedURL) return {state: 'navigation'};
  const matches = document.querySelectorAll('[data-testid="' + CSS.escape(id) + '"]');
  if (matches.length > 1) return {state: 'ambiguous'};
  const el = matches[0];
  if (!(el instanceof HTMLElement)) return {state: 'missing'};
  if (!el.checkVisibility({opacityProperty:true, visibilityProperty:true}) ||
      el.closest('[hidden],[inert],[aria-hidden="true"]')) return {state:'hidden'};
  el.scrollIntoView({block:'center',inline:'center',behavior:'instant'});
  const rect = el.getBoundingClientRect();
  if (!rect.width || !rect.height) return {state:'hidden'};
  if (action === 'expectVisible') return {state:'ready'};
  if (action === 'expectChecked') {
    if (!(el instanceof HTMLInputElement && ['checkbox','radio'].includes(el.type))) return {state:'denied'};
    return {state:String(el.checked)===value && !el.indeterminate ? 'ready':'checked'};
  }
  if (action === 'expectValue') {
    if (!(safeInput() || (el instanceof HTMLSelectElement && !el.multiple))) return {state:'denied'};
    return {state:el.value===value ? 'ready':'input'};
  }
  if (action === 'expectText') return {state:el.innerText.trim() === value ? 'ready' : 'text'};
  if (el.matches(':disabled') || el.closest('[aria-disabled="true"]')) return {state:'disabled'};
  const x = rect.left + rect.width/2, y = rect.top + rect.height/2;
  if (!el.contains(document.elementFromPoint(x,y))) return {state:'covered'};
  if (action === 'follow') {
    if (!(el instanceof HTMLAnchorElement) || !el.hasAttribute('href') ||
        el.href !== location.origin + value || (el.target && el.target !== '_self') ||
        el.hasAttribute('download') || el.hasAttribute('ping') ||
        document.querySelector('base[target]')) return {state:'denied'};
    return {state:'ready',x,y};
  }
  if (action === 'select') {
    if (!(el instanceof HTMLSelectElement) || el.multiple) return {state:'denied'};
    if (phase==='verify') return {state:el.value===value ? 'ready':'input'};
    const options = Array.from(el.options).filter(o => o.value===value);
    if (options.length>1) return {state:'ambiguous'};
    if (!options.length || options[0].matches(':disabled')) return {state:'option'};
    el.value=value;
    for (const type of ['input','change']) el.dispatchEvent(new Event(type,{bubbles:true}));
    return {state:'ready'};
  }
  if (action === 'click') {
    if (!(el instanceof HTMLButtonElement && (el.type === 'button' || !el.form)) &&
        !(el instanceof HTMLInputElement && ['checkbox','radio'].includes(el.type))) return {state:'denied'};
    return {state:'ready', x, y};
  }
  function safeInput() {
    return !el.readOnly && (el instanceof HTMLTextAreaElement ||
      (el instanceof HTMLInputElement && ['text','search'].includes(el.type)));
  }
  if (!safeInput()) return {state:'denied'};
  if (phase === 'verify') return {state:el.value === value ? 'ready' : 'input'};
  el.focus();
  el.select();
  return {state:document.activeElement === el && safeInput() ? 'ready' : 'denied'};
}`

// point holds the location and state of a control. A button can be visible but still have
// another element covering its center.
type point struct {
	State string
	X, Y  float64
}

// inspect asks the browser about one step without returning the page contents. A text
// comparison returns a short result such as text or ready.
func (p *page) inspect(step Step, phase string) (point, error) {
	var reply struct {
		Result           struct{ Value point }
		ExceptionDetails json.RawMessage
	}
	args := []params{{"value": step.TestID}, {"value": step.Action}, {"value": step.Value}, {"value": phase}, {"value": p.document}}
	if err := p.call("Runtime.callFunctionOn", params{
		"executionContextId": p.world, "functionDeclaration": inspectElement,
		"arguments": args, "returnByValue": true,
	}, &reply); err != nil {
		return point{}, err
	}
	if reply.ExceptionDetails != nil || reply.Result.Value.State == "" {
		return point{}, errProtocol
	}
	return reply.Result.Value, nil
}

// wait gives a changing page up to two seconds to reach the expected state. An unapproved
// navigation stops immediately.
func (p *page) wait(step Step, phase string) (point, error) {
	deadline := time.Now().Add(2 * time.Second)
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		pos, err := p.inspect(step, phase)
		if err != nil {
			return point{}, err
		}
		switch pos.State {
		case "ready":
			return pos, nil
		case "denied":
			return point{}, problem{"BLOCKED", "BROWSER_ACTION_DENIED"}
		case "navigation":
			return point{}, problem{"BLOCKED", "BROWSER_NAVIGATION_DENIED"}
		case "ambiguous":
			return point{}, problem{"FAIL", "ELEMENT_AMBIGUOUS"}
		}
		if time.Now().After(deadline) {
			code := map[string]string{"hidden": "ELEMENT_HIDDEN", "disabled": "ELEMENT_DISABLED", "missing": "ELEMENT_MISSING",
				"covered": "ELEMENT_COVERED", "text": "TEXT_MISMATCH", "input": "INPUT_MISMATCH", "option": "OPTION_UNAVAILABLE", "checked": "CHECKED_MISMATCH"}[pos.State]
			if code == "" {
				return point{}, errProtocol
			}
			return point{}, problem{"FAIL", code}
		}
		select {
		case <-p.ctx.Done():
			return point{}, p.ctx.Err()
		case <-tick.C:
		}
	}
}

// perform operates the reviewed control and checks the result. After typing into a text box it
// verifies the text actually appeared.
func (p *page) perform(step Step) error {
	pos, err := p.wait(step, "locate")
	if err != nil {
		return err
	}
	switch step.Action {
	case "fill":
		if err := p.call("Input.insertText", params{"text": *step.Value}, nil); err != nil {
			return err
		}
		_, err = p.wait(step, "verify")
		return err
	case "select":
		_, err = p.wait(step, "verify")
		return err
	case "click", "follow":
		for _, kind := range []string{"mousePressed", "mouseReleased"} {
			if step.Action == "follow" && kind == "mouseReleased" {
				p.pending = p.origin + *step.Value
				p.loaded = false
			}
			if err := p.call("Input.dispatchMouseEvent", params{
				"type": kind, "x": pos.X, "y": pos.Y, "button": "left", "clickCount": 1,
			}, nil); err != nil {
				return err
			}
		}
		if step.Action == "follow" {
			return p.awaitDocument()
		}
	case "expectText", "expectVisible", "expectValue", "expectChecked":
	default:
		return problem{"BLOCKED", "BROWSER_ACTION_DENIED"}
	}
	return nil
}
