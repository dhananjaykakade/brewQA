package browser

// Field discovery takes a snapshot of a single screen. It never types into a form. Run it again
// after an approved change to see newly revealed controls.

import "slices"

// FormInventory describes one rendered state. A zero form number means a
// standalone control. Only ordinals, fixed categories and flags leave Chrome.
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
}

// Field describes a control by its position, type and flags. A required email input stays
// recognizable without revealing the address.
type Field struct {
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
func (f *FormInventory) valid() bool {
	if f == nil || f.Fields == nil || len(f.Fields) > 256 || f.Hidden < 0 || f.Hidden > 5000 ||
		f.Omitted < 0 || f.Omitted > 5000-len(f.Fields)-f.Hidden || f.Omitted > 0 && len(f.Fields) != 256 {
		return false
	}
	groups := 0
	for _, field := range f.Fields {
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

// formDiscovery groups controls by their actual form owner, including fields linked from
// outside the form. A hidden input affects only the hidden count.
// This runs inside examine's isolated world and shares its 5,000-node limit.
// Never copy names, labels, options, patterns, values or other page strings.
const formDiscovery = `
 const forms={fields:[],hidden:0,omitted:0}, owners=new Map();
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
  forms.fields.push({
   form:owners.get(owner)||0,kind,labeled:labeled(el),
   inputMode:['numeric','decimal','email','tel','url','search'].includes(el.inputMode)?el.inputMode:'',
   required:el.matches(':required,[aria-required="true"]'),
   disabled:el.matches(':disabled')||!!el.closest('[aria-disabled="true"]'),
   readOnly:el.matches('[readonly],[aria-readonly="true"]'),
   multiple:el.matches('[multiple],[aria-multiselectable="true"]'),
   constrained:el.matches('[min],[max],[minlength],[maxlength],[step],[pattern]'),
   sensitive:kind==='password'||kind==='file'||
    /(?:^|\s)(?:cc-\S+|one-time-code|current-password|new-password|webauthn)(?:\s|$)/i.test(el.getAttribute('autocomplete')||'')
  });
 };
`
