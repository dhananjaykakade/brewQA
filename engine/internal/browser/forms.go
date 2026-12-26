package browser

// Each inspection reads one screen without typing. A guided visit compares the snapshots
// after approved actions so that even a field seen only before Back is recorded.

import "slices"

// FormInventory describes one rendered state. A zero form number means a
// standalone control. Advice is limited to fixed categories and invented examples.
//
// A page with 267 visible fields lists the first 256 and counts 11 as omitted. Hidden controls
// have a separate count.
type FormInventory struct {
	// Fields lists visible controls in page order, up to the first 256.
	Fields []Field `json:"fields"`
	// Hidden counts controls outside the visible form, including collapsed sections.
	Hidden int `json:"hidden"`
	// Omitted counts visible controls beyond the limit. Any positive value means a gap.
	Omitted int `json:"omitted"`
	// Changes compares screens in a guided visit, for example before and after Next.
	Changes []FormChange `json:"changes,omitempty"`
}

// Field describes a control by its position, type and flags. A required email input stays
// recognizable without revealing the address.
type Field struct {
	// ID follows a control while the same page is open. Its position can change on Back.
	ID int `json:"fieldId,omitempty"`
	// Form groups fields from the same form. Zero means there is no form owner.
	Form int `json:"form"`
	// Kind describes the control, such as a checkbox or a date picker.
	Kind string `json:"kind"`
	// InputMode describes a suggested keyboard, such as numeric for a postal code.
	InputMode string `json:"inputMode,omitempty"`
	// Labeled records whether the page check could find a name for this control.
	Labeled bool `json:"labeled"`
	// Required records a rule declared on the page. The server may have more rules.
	Required bool `json:"required"`
	// Invalid means the browser or page currently flags this control, for example
	// when an email address is incomplete. The error text and typed answer stay private.
	Invalid bool `json:"invalid,omitempty"`
	// Disabled marks a control that the page currently declares unavailable.
	Disabled bool `json:"disabled,omitempty"`
	// ReadOnly means the page declares the field can be read but cannot be edited.
	ReadOnly bool `json:"readOnly,omitempty"`
	// Multiple identifies controls that declare support for more than one choice.
	Multiple bool `json:"multiple,omitempty"`
	// Constrained flags a limit, such as a maximum length, without copying the rule.
	Constrained bool `json:"constrained,omitempty"`
	// Sensitive flags known private input hints. Other fields may still hold personal data.
	Sensitive bool `json:"sensitive,omitempty"`
	// Suggestion is only requested for a local review. It cannot change the approved steps.
	Suggestion *Suggestion `json:"suggestion,omitempty"`
}

// fieldKinds limits the answers to known control categories. A custom picker is called custom
// so its behavior can be reviewed manually.
var fieldKinds = []string{
	"text", "search", "tel", "url", "email", "password", "date", "month", "week",
	"time", "datetime-local", "number", "range", "color", "checkbox", "radio",
	"file", "select", "textarea", "custom",
}

// valid checks the browser reply before sharing it. A negative count, invented field type or
// impossible group number invalidates the reply.
func (f *FormInventory) valid(suggest, track bool) bool {
	if f == nil || f.Fields == nil || f.Changes != nil || len(f.Fields) > 256 || f.Hidden < 0 || f.Hidden > 5000 ||
		f.Omitted < 0 || f.Omitted > 5000-len(f.Fields)-f.Hidden || f.Omitted > 0 && len(f.Fields) != 256 {
		return false
	}
	groups := 0
	seen := map[int]bool{}
	for _, field := range f.Fields {
		// At most 256 fields in each of thirteen observations (start plus twelve steps).
		if track && (field.ID < 1 || field.ID > 13*256 || seen[field.ID]) || !track && (field.ID != 0 || field.Invalid) {
			return false
		}
		seen[field.ID] = true
		if (field.Suggestion != nil) != suggest || suggest && !field.explain() {
			return false
		}
		switch field.InputMode {
		case "", "numeric", "decimal", "email", "tel", "url", "search":
		default:
			return false
		}
		if field.Form < 0 || field.Form > groups+1 || !slices.Contains(fieldKinds, field.Kind) {
			return false
		}
		groups = max(groups, field.Form)
	}
	return true
}

// privateControl recognizes fields where a plausible answer would be unsafe. For example,
// some pages use a plain text box for a one-time code. During recording the
// reviewed test ID can identify that field too. Only the decision leaves Chrome.
const privateControl = `
 const sensitive=(el,reviewedID='')=>{
  if(['password','file'].includes(el.type) ||
   /(?:^|\s)(?:cc-\S+|one-time-code|current-password|new-password|webauthn|transaction-\S+)(?:\s|$)/i.test(el.getAttribute('autocomplete')||''))return true;
  const refs=el.getAttribute('aria-labelledby')?.trim().split(/\s+/,9)||[];
  // Unusually many labels need manual review. Keep the extra text checks bounded.
  if(refs.length>8 || el.labels?.length>8)return true;
  return [reviewedID,el.name,el.id,el.title,el.getAttribute('aria-label'),el.getAttribute('placeholder'),
    ...Array.from(el.labels||[],label=>label.textContent),
    ...refs.map(id=>document.getElementById(id)?.textContent)].some(hint=>
    hint?.length>512 || /password|passcode|credit.?card|card.?number|security.?code|one.?time|secret|api.?key|token|bank|payment.?instructions|account.?number|tax.?id|social.?security|(?:^|[^a-z])(?:pin|otp|cvc|cvv|ssn|iban)(?:$|[^a-z])/i.test(hint||''));
 };
`

// formDiscovery groups controls by their actual form owner, including fields linked from
// outside the form. A hidden input affects only the hidden count.
// This runs inside examine's isolated world and shares its 5,000-node limit.
// Never copy names, labels, options, patterns, values or other page strings.
const formDiscovery = privateControl + pickExample + `
 const forms={fields:[],hidden:0,omitted:0}, owners=new Map();
 // Keep anonymous numbers in the isolated world. No attributes are added to the page.
 const identity=Symbol.for('brewqa.fields');
 const tracker=track ? (globalThis[identity]??={ids:new WeakMap(),last:0}) : null;
 const inspectField=el=>{
  let kind;
  if(el instanceof HTMLInputElement){
   kind=el.type;
   if(['button','submit','reset','image'].includes(kind))return;
  }else if(el instanceof HTMLSelectElement)kind='select';
  else if(el instanceof HTMLTextAreaElement)kind='textarea';
  else if(el instanceof HTMLElement && (
   ['textbox','combobox','listbox','checkbox','radio','switch','spinbutton','slider','searchbox'].includes(el.getAttribute('role')) ||
   (el.isContentEditable&&!el.parentElement?.isContentEditable)))kind='custom';
  else return;
  if(kind==='hidden' || el.closest('[hidden],[inert],[aria-hidden="true"]') ||
     !el.checkVisibility({opacityProperty:true,visibilityProperty:true}) ||
     !el.getBoundingClientRect().width || !el.getBoundingClientRect().height){
   forms.hidden++;
   return;
  }
  if(forms.fields.length>=256){forms.omitted++;return;}
  const owner=kind==='custom'?el.closest('form,[role=form]'):el.form||el.closest('[role=form]');
  if(owner&&!owners.has(owner))owners.set(owner,owners.size+1);
  const field={
   form:owners.get(owner)||0,kind,labeled:labeled(el),
   inputMode:['numeric','decimal','email','tel','url','search'].includes(el.inputMode)?el.inputMode:'',
   required:el.matches(':required,[aria-required="true"]'),
   disabled:el.matches(':disabled')||!!el.closest('[aria-disabled="true"]'),
   readOnly:el.matches('[readonly],[aria-readonly="true"]'),
   multiple:el.matches('[multiple],[aria-multiselectable="true"]'),
   constrained:el.matches('[min],[max],[minlength],[maxlength],[step],[pattern]'),
   sensitive:sensitive(el)
  };
  if(tracker){
   if(!tracker.ids.has(el))tracker.ids.set(el,++tracker.last);
   field.fieldId=tracker.ids.get(el);
   field.invalid=el.matches(':invalid,[aria-invalid="true"]');
  }
  if(examples)field.suggestion=suggest(el,field);
  forms.fields.push(field);
 };
`
