package browser

// Suggestions are examples to review, never instructions for the browser. A trial value is
// checked on a detached input so a real field and its change handlers are left alone.
// See https://developer.mozilla.org/en-US/docs/Web/HTML/Guides/Constraint_validation
// and https://www.rfc-editor.org/rfc/rfc2606 for the reserved .test domain.

import "slices"

// Suggestion gives either an invented answer, a question for the owner, or a reason to skip.
// For example, a list of billing options needs a decision, even when one option looks obvious.
type Suggestion struct {
	// Value is a fixed example, such as Sam. No answer is provided when a choice is needed.
	Value string `json:"value,omitempty"`
	// Reason explains why the example fits or why this field should be left alone.
	Reason string `json:"reason"`
	// Question tells the reviewer what decision is missing before preparing a new check.
	Question string `json:"question,omitempty"`
}

// examples is the entire set of permitted answers. A minimum of five can select 5 or 10
// from this list, but a page cannot make us print its own minimum, label or default value.
var examples = map[string][]string{
	"name":           {"Sam Taylor", "Sam", "Jo"},
	"email":          {"sam@example.test", "a@b.test"},
	"url":            {"https://example.test/"},
	"description":    {"Demo service", "Sample", "Test"},
	"search":         {"coffee", "tea"},
	"number":         {"1", "2", "3", "5", "10", "12", "20", "25", "50", "100", "0.5", "0"},
	"date":           {"2030-05-14", "2026-01-01"},
	"month":          {"2030-05"},
	"week":           {"2030-W20"},
	"time":           {"10:00", "12:30"},
	"datetime-local": {"2030-05-14T10:00"},
	"color":          {"#2463eb"},
}

// explain accepts only a known choice and supplies all the wording locally. A browser
// response containing a copied address or an invented explanation is a protocol error.
func (f Field) explain() bool {
	s := f.Suggestion
	if s == nil || s.Question != "" {
		return false
	}
	if f.Disabled || f.ReadOnly {
		*s = Suggestion{Reason: "Leave this field as it is. It cannot be edited here."}
		return true
	}
	if f.Sensitive || f.Kind == "password" || f.Kind == "file" {
		*s = Suggestion{
			Reason:   "This field may contain private information. Do not use real data.",
			Question: "Which approved sample should we use, or should we skip this step?",
		}
		return true
	}
	if !f.Labeled || f.Multiple || f.Kind == "custom" {
		*s = Suggestion{Reason: "The purpose or input method needs review.", Question: "What should a tester do with this control?"}
		return true
	}
	if s.Value == "" {
		switch s.Reason {
		case "choice":
			s.Reason = "Selecting an option may change the next step or give consent."
			s.Question = "Which choice should the test make and what should appear next?"
		case "rules":
			s.Reason = "No example was verified against these input rules."
			s.Question = "Which invented value fits the required format or range?"
		case "ask":
			s.Reason = "The field does not identify a safe example."
			s.Question = "What is this field for and what invented answer should the test use?"
		default:
			return false
		}
		return true
	}
	if !slices.Contains(examples[s.Reason], s.Value) {
		return false
	}
	switch s.Reason {
	case "name":
		s.Reason = "An invented name that fits the field length."
	case "email":
		s.Reason = "An invented address with a reserved .test ending that fits the field length."
	case "url":
		s.Reason = "A sample web address using the reserved .test domain."
	case "description", "search":
		s.Reason = "Sample text that fits the field length."
	case "number":
		s.Reason = "A sample quantity that fits the field length."
		if f.Kind == "number" {
			s.Reason = "A sample number within the browser's range and step rules."
		}
	default:
		s.Reason = "A sample in the browser's accepted format and range."
	}
	return true
}

// pickExample considers only explicit hints and a short list of familiar field purposes.
// Names and labels stay inside the isolated browser. A pattern is a rule supplied by the
// page, so ask for guidance instead of interpreting it as a recipe for generating text.
// See https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Attributes/autocomplete
const pickExample = `
 const suggest=(el,field)=>{
  const ask={reason:'ask'}, rules={reason:'rules'};
  if(field.disabled || field.readOnly || !field.labeled || field.sensitive ||
     field.multiple || field.kind==='custom')return ask;
  if(['checkbox','radio','select'].includes(field.kind))return {reason:'choice'};
  if(el.hasAttribute('pattern') || el.hasAttribute('list'))return rules;
  let group=field.kind;
  if(group==='text'||group==='textarea'){
   const hint=(el.autocomplete || '').split(/\s+/).at(-1);
   const purpose=(hint && hint!=='on' && hint!=='off' ? hint :
     el.getAttribute('aria-label') || el.labels?.[0]?.textContent || el.name || '').trim().toLowerCase();
   if(/^(full name|name|given-name|family-name)$/.test(purpose))group='name';
   else if(/^(email|email address|company email|client email)$/.test(purpose))group='email';
   else if(/^(description|notes?|message)$/.test(purpose))group='description';
   else if(/^(quantity|qty)$/.test(purpose))group='number';
   else return ask;
  }
  if(!Object.hasOwn(examples,group))return ask;
  // Native validity ignores length on programmatic assignments. Check it explicitly.
  // A fresh control avoids reading the live answer or triggering the page's event handlers.
  const probe=document.createElement('input');
  probe.type=group==='email'||group==='url' ? group : field.kind;
  if(['number','date','month','week','time','datetime-local'].includes(probe.type)){
   // The declared default, when present, can set the step base if there is no minimum.
   for(const attr of ['min','max','step','value']){
    if(el.hasAttribute(attr))probe.setAttribute(attr,el.getAttribute(attr));
   }
  }
  for(const value of examples[group]){
   if(value.length<el.minLength || (el.maxLength>=0 && value.length>el.maxLength))continue;
   probe.value=value;
   if(probe.value===value && probe.validity.valid)return {reason:group,value};
  }
  return rules;
 };
`
