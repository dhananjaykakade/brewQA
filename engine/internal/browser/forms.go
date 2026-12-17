package browser

import "slices"

// FormInventory describes one rendered state. A zero form number means a
// standalone control. Only ordinals, fixed categories and flags leave Chrome.
type FormInventory struct {
	Fields  []Field `json:"fields"`
	Hidden  int     `json:"hidden"`
	Omitted int     `json:"omitted"`
}

type Field struct {
	Form        int    `json:"form"`
	Kind        string `json:"kind"`
	InputMode   string `json:"inputMode,omitempty"`
	Labeled     bool   `json:"labeled"`
	Required    bool   `json:"required"`
	Disabled    bool   `json:"disabled,omitempty"`
	ReadOnly    bool   `json:"readOnly,omitempty"`
	Multiple    bool   `json:"multiple,omitempty"`
	Constrained bool   `json:"constrained,omitempty"`
	Sensitive   bool   `json:"sensitive,omitempty"`
}

var fieldKinds = []string{
	"text", "search", "tel", "url", "email", "password", "date", "month", "week",
	"time", "datetime-local", "number", "range", "color", "checkbox", "radio",
	"file", "select", "textarea", "custom",
}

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
