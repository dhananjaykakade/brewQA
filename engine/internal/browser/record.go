package browser

// A guided recording uses a fresh browser. The person chooses a number in the
// terminal. The page never supplies actions or receives unreviewed keystrokes.

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

// Choice names one permitted action. For example, "Change the blend" can apply
// the approved sample option while the tester decides when to use it.
type Choice struct {
	// Label is the public description shown at review, such as Add milk.
	Label string `json:"label"`
	// Step holds the permitted control and any invented answer in the menu only.
	Step
}

// Gesture is the only per-action evidence. Choice 2 and a fingerprint can
// recognize a changed checkbox without saving its label, selector or value.
type Gesture struct {
	// Choice is the one-based number shown to the tester, even if other options disappeared.
	Choice int `json:"choice"`
	// Stamp is the fingerprint used to compare that control on the next visit.
	Stamp string `json:"targetSHA256"`
}

// Option describes one remaining choice in the terminal, for example
// "2. Add milk". Only the owner-supplied alias is shown, never page content.
type Option struct {
	// Number identifies the same choice in the original menu and in the review.
	Number int `json:"choice"`
	// Label and Action describe what will happen, for example Add milk (click).
	Label  string `json:"label"`
	Action string `json:"action"`
}

// Pick asks for a choice number. Zero finishes the visit and a negative
// number discards it. A caller must stop waiting when the context expires.
type Pick func(context.Context, []Option, int) int

// Keep descriptions short and safe to print, and accept only complete fingerprints.
var (
	menuLabel    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 ._-]{0,47}$`)
	controlStamp = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// ValidMenu checks every possible action up front. For example, hiding a submit
// action at the bottom of a menu invalidates the whole recording before launch.
func ValidMenu(target, path string, assets []string, marker string, checks []Step, menu []Choice) bool {
	if len(checks) != 2 || len(menu) == 0 || len(menu) > 10 {
		return false
	}
	steps := []Step{checks[0]}
	seen := make(map[string]bool)
	for _, choice := range menu {
		key := strings.ToLower(choice.Label)
		if !menuLabel.MatchString(choice.Label) || strings.TrimSpace(key) != key || seen[key] || !recordable(choice.Action) {
			return false
		}
		seen[key] = true
		steps = append(steps, choice.Step)
	}
	steps = append(steps, checks[1])
	return NewWorkflow(marker, steps) != nil && ValidFormScope(target, path, assets, steps)
}

// recordable allows one-page interactions only. Following a link or submitting
// a form needs permissions that the recorder never grants.
func recordable(action string) bool {
	return action == "fill" || action == "click" || action == "select" || action == "toggle"
}

// ValidGestures rejects missing fingerprints and repeated choices. For
// example, one Add item choice cannot add two items in the same visit.
func ValidGestures(actions []Gesture, count int) bool {
	if len(actions) == 0 || count < 1 || count > 10 || len(actions) > count {
		return false
	}
	var used [11]bool
	for _, g := range actions {
		if g.Choice < 1 || g.Choice > count || used[g.Choice] || !controlStamp.MatchString(g.Stamp) {
			return false
		}
		used[g.Choice] = true
	}
	return true
}

// validReplay ensures that each intervening action has a guard. For example,
// losing the last fingerprint cannot turn a recorded click into an ordinary click.
func validReplay(o *Observation, steps []Step) bool {
	if o.ErrorTestID == "" || o.recorder != nil || o.AllowSubmit || o.CollectForms ||
		len(o.Replay)+2 != len(steps) || !ValidGestures(o.Replay, 10) {
		return false
	}
	for _, s := range steps[1 : len(steps)-1] {
		if !recordable(s.Action) {
			return false
		}
	}
	return true
}

// recorder keeps choices in memory until the closing text and audit both pass.
// A cancelled attempt, for example, never produces a partial replay.
type recorder struct {
	menu    []Choice
	pick    Pick
	actions []Gesture
}

// Record visits the approved page with the same checks as replay. Only a
// completed visit can return a recording, for example milk followed by decaf.
func Record(ctx context.Context, name, target, path string, assets []string, marker string, checks []Step, menu []Choice, pick Pick) ([]Gesture, error) {
	if pick == nil || !ValidMenu(target, path, assets, marker, checks, menu) {
		return nil, errors.New("RECORDING_SCOPE_DENIED")
	}
	r := &recorder{menu: menu, pick: pick}
	o := &Observation{Audit: true, Journey: true, ErrorTestID: marker, recorder: r}
	result, _ := Observe(ctx, name, target, path, assets, checks, o)
	if result.Outcome != "PASS" {
		return nil, errors.New(result.Code)
	}
	return r.actions, nil
}

// choose offers only controls that are available now. After a choice such as
// opening a collapsed section, a newly visible control can join the next menu.
func (r *recorder) choose(p *page) error {
	used := make([]bool, len(r.menu))
	for {
		var options []Option
		stamps := make(map[int]string)
		for i, choice := range r.menu {
			if used[i] {
				continue
			}
			pos, err := p.inspect(choice.Step, "offer")
			if err != nil {
				return err
			}
			switch pos.State {
			case "screenError":
				return problem{"FAIL", "SCREEN_ERROR"}
			case "navigation":
				return problem{"BLOCKED", "BROWSER_NAVIGATION_DENIED"}
			case "ready":
				if !controlStamp.MatchString(pos.Stamp) {
					return errProtocol
				}
				options = append(options, Option{i + 1, choice.Label, choice.Action})
				stamps[i+1] = pos.Stamp
			}
		}
		if len(options) == 0 && len(r.actions) == 0 {
			return problem{"BLOCKED", "NO_RECORDABLE_CONTROLS"}
		}
		n := r.pick(p.ctx, options, len(r.actions))
		if err := p.ctx.Err(); err != nil {
			return err
		}
		if n == 0 && len(r.actions) > 0 {
			return nil
		}
		if n < 0 {
			return problem{"BLOCKED", "RECORDING_CANCELLED"}
		}
		stamp, ok := stamps[n]
		if !ok {
			return problem{"BLOCKED", "RECORDING_CHOICE_DENIED"}
		}
		p.guard = stamp
		err := p.perform(r.menu[n-1].Step)
		p.guard = ""
		if err != nil {
			return err
		}
		used[n-1] = true
		r.actions = append(r.actions, Gesture{n, stamp})
	}
}

// recordingGuard runs in the isolated page world. A changed label, control type,
// form or option must stop the visit before a side effect. For example, replacing
// "Add line" with "Remove line" while reusing its test ID cannot spend the click.
// The browser hashes bounded metadata locally. It never fingerprints typed answers.
// See https://developer.mozilla.org/en-US/docs/Web/API/SubtleCrypto/digest
// https://developer.mozilla.org/en-US/docs/Web/API/HTMLInputElement/labels
// and https://developer.mozilla.org/en-US/docs/Web/API/HTMLElement/click
const recordingGuard = `
  if ((phase==='offer' || guard) && phase!=='verify') {
    const deny={state:guard?'changed':'denied'};
    // A generic field labelled "Code" might still have a test ID such as one-time-code.
    if (sensitive(el,id) || el.isContentEditable) return deny;
    if (action==='click') {
      if (!(el instanceof HTMLButtonElement && el.type==='button') &&
          !(el instanceof HTMLInputElement && ['checkbox','radio'].includes(el.type))) return deny;
    } else if (action==='toggle') {
      if (el.localName!=='summary' || el.parentElement?.localName!=='details' ||
          el.parentElement.querySelector(':scope > summary')!==el ||
          el.querySelector('a,button,input,select,textarea,[role=button]')) return deny;
    } else if (action==='fill') {
      if (!safeInput()) return deny;
    } else if (action==='select') {
      if (!(el instanceof HTMLSelectElement) || el.multiple || el.options.length>256) return deny;
    } else return deny;

    // Only the selected option's display label matters. Never read a text box's value.
    const identity=()=>{
      const option=action==='select'?Array.from(el.options).filter(o=>o.value===value):[];
      if (action==='select' && (option.length!==1 || option[0].matches(':disabled'))) return '';
      const refs=el.getAttribute('aria-labelledby')?.trim().split(/\s+/,9)||[];
      if (refs.length>8 || el.labels?.length>8) return '';
      const form=el.form;
      const shape=JSON.stringify([id,action,el.localName,el.type,el.id,el.name,el.title,
        el.getAttribute('role'),el.getAttribute('aria-label'),el.getAttribute('placeholder'),
        refs.map(ref=>document.getElementById(ref)?.textContent),
        Array.from(el.labels||[],label=>label.textContent),
        Boolean(form),form?.getAttribute('id'),form?.getAttribute('name'),form?.getAttribute('action'),
        el.parentElement?.closest('[data-testid]')?.getAttribute('data-testid'),
        action==='click'||action==='toggle'?el.textContent:null,
        el.checked,el.indeterminate,el.parentElement?.open,el.getAttribute('aria-expanded'),
        el.getAttribute('aria-pressed'),el.getAttribute('aria-checked'),option[0]?.label,
        el.required,el.readOnly,el.multiple,el.min,el.max,el.step]);
      return shape.length<=4096?shape:'';
    };
    const shape=identity();
    if (!shape || !crypto.subtle) return deny;
    const hash=await crypto.subtle.digest('SHA-256',new TextEncoder().encode(shape));
    const stamp=Array.from(new Uint8Array(hash),b=>b.toString(16).padStart(2,'0')).join('');
    // Hashing yields to the page. Recheck the exact node before using it.
    const current=find(id);
    if (location.href!==approvedURL || current.length!==1 || current[0]!==el ||
        shape!==identity() || sensitive(el,id) || el.isContentEditable || el.matches(':disabled') || notDrawn(el) ||
        el.closest('[hidden],[inert],[aria-hidden="true"],[aria-disabled="true"]')) return deny;
    if (phase==='offer') return {state:'ready',stamp};
    if (stamp!==guard || !el.contains(document.elementFromPoint(x,y))) return deny;
    const alerts=find(errorID);
    if (alerts.length>1 || (alerts.length && !notDrawn(alerts[0]))) return {state:'screenError'};
    // Act on this node in the same turn. Never replay stale screen coordinates.
    if (action==='fill') {
      el.value=value;
      el.dispatchEvent(new Event('input',{bubbles:true}));
      return {state:'ready'};
    }
    if (action==='click' || action==='toggle') {
      el.click();
      return {state:'ready'};
    }
    // The normal select branch below applies the approved option synchronously.
  }
`
