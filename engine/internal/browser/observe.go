package browser

// Inspect the final browser screen. A missing label, broken image or changed screenshot can
// explain a problem even when the page returned a successful status.
// See https://chromedevtools.github.io/devtools-protocol/

import (
	"encoding/base64"
	"encoding/json"

	"github.com/dhananjaykakade/brewQA/engine/internal/visual"
)

// Observation is transient. Raw pixels never enter a report or MCP response.
//
// An approved audit can return a field list for immediate display. Saved evidence keeps the
// regular issue counts.
type Observation struct {
	// Audit and Capture tell the browser whether to inspect the page or take a picture.
	Audit, Capture bool
	// CollectForms asks for an anonymous field list alongside an approved audit.
	CollectForms bool `json:"-"`
	// Suggest requests invented examples, such as a .test email address, without typing.
	Suggest bool `json:"-"`
	// Journey enables the audited form actions, for example a required-field check.
	Journey bool `json:"-"`
	// Rule records the final comparison only. A missing first step leaves it unchecked.
	Rule *Rule `json:"-"`
	// ErrorTestID names the one error panel that must stay out of view during a workflow.
	ErrorTestID string `json:"-"`
	// Matched counts confirmed text steps, for example two before a failed third screen.
	Matched int `json:"-"`
	// Replay pins the controls chosen between the opening and closing text checks.
	Replay []Gesture `json:"-"`
	// recorder is local to the terminal. A plan cannot start an input session.
	recorder *recorder
	// AllowSubmit is a separate operator grant to rehearse the approved local submit event.
	AllowSubmit bool `json:"-"`
	// Forms holds the last screen and any step history for immediate display in the terminal.
	Forms *FormInventory `json:"-"`
	// Sample is the optional benchmark callback that measures browser resource use.
	Sample Sampler `json:"-"`
	// Issues counts known problems, for example two unlabeled fields.
	Issues []visual.Issue
	// PNG holds the picture temporarily, before validation and local storage.
	PNG []byte `json:"-"`
}

// configureViewport sets the same screen dimensions for repeat visits. A wider desktop window
// should not change the comparison.
func (p *page) configureViewport() error {
	return p.call("Emulation.setDeviceMetricsOverride", params{"width": visual.Width, "height": visual.Height, "deviceScaleFactor": 1, "mobile": false}, nil)
}

// examine checks the page after it has had time to draw. Before an approved screenshot,
// editable controls must be masked successfully.
// Run only this fixed function in the isolated world after approved actions.
// No selectors, expressions, findings text or pixels come from the plan.
const examine = `async function(expected, audit, capture, collectForms, examples, track) {
 if(location.href!==expected || window!==window.top)return {state:'navigation'};
 await document.fonts.ready;
 const frame=()=>new Promise(resolve=>requestAnimationFrame(()=>resolve()));
 await frame();
 const counts=[0,0,0,0,0,0];
 const ids=new Set(), fields=[];
 const walker=document.createTreeWalker(document,NodeFilter.SHOW_ELEMENT);
 const visible=el=>el.getClientRects().length && getComputedStyle(el).visibility==='visible';
 const named=el=>!!(el.getAttribute('aria-label')?.trim()||el.title?.trim()||
  el.getAttribute('aria-labelledby')?.trim().split(/\s+/).some(id=>document.getElementById(id)?.textContent?.trim()));
 const labeled=el=>named(el)||Array.from(el.labels||[]).some(label=>label.textContent.trim());
` + formDiscovery + `
 let nodes=0;
 for(let el=walker.nextNode();el;el=walker.nextNode()) {
  if(++nodes>5000)return {state:'limit'};
  if(capture && el.matches('input,textarea,select,[contenteditable]')) fields.push(el);
  if(collectForms)inspectField(el);
  if(!audit)continue;
  if(el.id){if(ids.has(el.id))counts[0]++; ids.add(el.id);}
  if(el instanceof HTMLImageElement && visible(el)){
   if(!el.hasAttribute('alt')&&!named(el)&&!['presentation','none'].includes(el.getAttribute('role')))counts[1]++;
   if(el.complete && !el.naturalWidth && (el.hasAttribute('src')||el.hasAttribute('srcset')))counts[2]++;
  }
  if(el.matches('input:not([type=hidden],[type=button],[type=submit],[type=reset],[type=image]),textarea,select') &&
     visible(el) && !labeled(el))counts[3]++;
  if(el.matches('button,[role=button]') && visible(el) && !named(el) && !el.innerText?.trim() &&
     !Array.from(el.querySelectorAll('img[alt]')).some(img=>img.alt.trim())) counts[4]++;
 }
 if(audit && document.documentElement.scrollWidth>document.documentElement.clientWidth+1)counts[5]=1;
 if(capture){
  for(const animation of document.getAnimations())animation.pause();
  for(const el of fields){
   el.style.setProperty('transition','none','important');
   el.style.setProperty('opacity','0','important');
  }
  await frame();
  if(fields.some(el=>getComputedStyle(el).opacity!=='0'))return {state:'mask'};
 }
 return location.href===expected?{state:'ok',counts,forms:collectForms?forms:undefined}:{state:'navigation'};
}`

// issueCodes gives each counted issue a fixed name. Two unlabeled controls can be reported
// together without copying either field.
var issueCodes = [...]string{"DUPLICATE_ID", "MISSING_IMAGE_ALT", "BROKEN_IMAGE", "UNLABELED_FIELD", "UNNAMED_BUTTON", "HORIZONTAL_OVERFLOW"}

// observePage validates the counts and any requested inventory before accepting a screenshot.
// Intermediate observations only inspect fields. For example, the form shown after Back
// is compared with the preceding screen without taking extra pictures or issuing a verdict.
func (p *page) observePage(o *Observation, step int, action string, final bool) error {
	var reply struct {
		Result struct {
			Value struct {
				State  string
				Counts []int
				Forms  *FormInventory
			}
		}
		ExceptionDetails json.RawMessage
	}
	var choices map[string][]string
	if o.CollectForms && o.Suggest {
		choices = examples
	}
	audit := o.Audit && final
	capture := o.Capture && final
	args := []params{{"value": p.document}, {"value": audit}, {"value": capture}, {"value": o.CollectForms}, {"value": choices}, {"value": o.Journey && o.CollectForms}}
	if err := p.call("Runtime.callFunctionOn", params{"executionContextId": p.world, "functionDeclaration": examine, "arguments": args, "awaitPromise": true, "returnByValue": true}, &reply); err != nil {
		return err
	}
	if reply.ExceptionDetails != nil {
		return errProtocol
	}
	value := reply.Result.Value
	switch value.State {
	case "navigation":
		return problem{"BLOCKED", "BROWSER_NAVIGATION_DENIED"}
	case "limit":
		return problem{"BLOCKED", "DOM_LIMIT"}
	case "mask":
		return problem{"BLOCKED", "SCREENSHOT_MASK_FAILED"}
	case "ok":
	default:
		return errProtocol
	}
	if len(value.Counts) != len(issueCodes) {
		return errProtocol
	}
	for i, n := range value.Counts {
		if n < 0 || n > 5000 || (!audit && n != 0) {
			return errProtocol
		}
		if n != 0 {
			o.Issues = append(o.Issues, visual.Issue{Code: issueCodes[i], Count: n})
		}
	}
	if o.CollectForms {
		if !o.Audit || !value.Forms.valid(o.Suggest, o.Journey) {
			return errProtocol
		}
		if o.Journey {
			value.Forms.compare(o.Forms, step, action)
		}
		o.Forms = value.Forms
	}
	if capture {
		var screen struct{ Data string }
		if err := p.call("Page.captureScreenshot", params{"format": "png", "fromSurface": true, "captureBeyondViewport": false}, &screen); err != nil {
			return err
		}
		if len(screen.Data) == 0 || len(screen.Data) > base64.StdEncoding.EncodedLen(visual.MaxBytes) {
			return problem{"ERROR", "SCREENSHOT_INVALID"}
		}
		data, err := base64.StdEncoding.DecodeString(screen.Data)
		if err != nil || len(data) > visual.MaxBytes {
			return problem{"ERROR", "SCREENSHOT_INVALID"}
		}
		o.PNG = data
	}
	if len(o.Issues) != 0 {
		return problem{"FAIL", "DOM_ISSUES"}
	}
	return nil
}
