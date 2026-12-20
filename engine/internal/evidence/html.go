package evidence

// The saved HTML report can be opened after the local test server has stopped.
// See https://pkg.go.dev/html/template

import "html/template"

// page lays out a completed run for reading offline. A task name containing angle brackets must
// appear as text and cannot become a command in the report.
// The report is a single offline document. No scripts, external assets,
// untrusted HTML fragments or executable links are needed.
var page = template.Must(template.New("run").Parse(`<!doctype html>
<html lang="en"><head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'">
<title>BrewQA · {{.Report.PlanID}} · {{.Report.Verdict}}</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#f7f5ef;color:#28251f;font:16px/1.55 system-ui,sans-serif}
main{max-width:64rem;margin:auto;padding:clamp(1rem,5vw,4.5rem)}header,footer{display:flex;flex-wrap:wrap;justify-content:space-between;gap:.75rem;color:#625a50}
header{border-bottom:1px solid #d8d3ca;padding-bottom:1.25rem}strong{color:#69371d}h1{font-size:clamp(1.75rem,5vw,3rem);line-height:1.1;margin:2.5rem 0 .75rem;letter-spacing:-.035em}
p{margin:.5rem 0}section{overflow:auto;border:1px solid #d8d3ca;border-radius:.75rem;margin:2rem 0;background:white}
table{border-collapse:collapse;width:100%;text-align:left;font-variant-numeric:tabular-nums}
th,td{padding:.85rem .75rem;vertical-align:top}thead{background:#ebe7de;color:#51493e;font-size:.85rem}
thead th:last-child{width:13rem}
tbody tr{border-top:1px solid #eeeae3}td[data-label=Time]{white-space:nowrap}code{overflow-wrap:anywhere}
[data-outcome]{color:#794508;font-weight:650}[data-outcome=PASS]{color:#15603e}[data-outcome=FAIL],[data-outcome=ERROR]{color:#ab2621}
footer{font-size:.875rem;margin-top:2rem}small{font-weight:400;color:#655c53}
/* Keep both sides of a comparison in view on phones, even with scripts disabled. */
@media(max-width:52rem){
table,tbody,tr,tbody th{display:block}
thead{position:absolute;width:1px;height:1px;overflow:hidden;clip-path:inset(50%)}
tbody th{background:#ebe7de}tbody tr{padding-bottom:.5rem}
td{display:grid;grid-template-columns:5.25rem minmax(0,1fr);gap:.5rem;padding:.4rem .75rem}
td::before{content:attr(data-label);font-weight:500;color:#655c53}
}
</style></head>
<body><main>
<header><strong>BrewQA / {{if and .Report.Results (or (index .Report.Results 0).Kind (index .Report.Results 0).Browser)}}Americano{{else}}Espresso{{end}}</strong><time>{{.StartedAt.Format "2006-01-02 15:04:05 UTC"}}</time></header>
{{with .Report}}
<h1>{{.Verdict}}</h1>
<p>Plan <code>{{.PlanID}}</code> · {{len .Results}} of {{.TotalTasks}} check{{if ne .TotalTasks 1}}s{{end}} in scope</p>
{{if and .Results (index .Results 0).Rule}}
<p>An invalid example passes when the app rejects it as expected. “Not checked” means the comparison could not finish.</p>
{{end}}
{{if and .Results (index .Results 0).Workflow}}
<p>HTTP 200 means the page opened. Each confirmed result means the expected text was visible without the error marked in your plan.</p>
{{end}}
{{if .RetestOf}}<p>Retest of <code>{{.RetestOf}}</code></p>
<p>Selected {{range .Selected}}<code>{{.}}</code> {{end}} and their prerequisites. Other checks were not rerun.</p>{{end}}
<section aria-label="Check results"><table>
<thead><tr><th>Check</th><th>Outcome</th><th>Expected</th><th>Actual</th><th>Time</th><th>Reason</th></tr></thead>
<tbody>{{range .Results}}<tr>
<th scope="row"><code>{{.ID}}</code><br><small>{{if .Required}}Required{{else}}Optional{{end}}{{if .Kind}} · {{.Kind}}{{end}}{{if .Browser}} · {{.Browser}}{{if .Steps}} · {{.Steps}} steps{{end}}{{if .Audit}} · Page checks{{end}}{{end}}</small>
{{with .Rule}}<br><small>{{.Case}} case</small>{{end}}
{{range .Issues}}<br><code>{{.Code}}</code> × {{.Count}}{{end}}
{{if and .Capture (not .Visual)}}<br><small>Screenshot unavailable</small>{{end}}
{{with .Visual}}<br><a href="shot-{{.SHA256}}.png">Screenshot</a>
{{if .DiffSHA256}} · <a href="diff-{{.DiffSHA256}}.png">Difference map</a>{{end}}
{{if .ChangedPixels}}<br><small>{{.ChangedPixels}} changed pixels · limit {{.MaxChangedPixels}}</small>{{end}}
{{end}}</th>
<td data-label="Outcome" data-outcome="{{.Outcome}}">{{.Outcome}}</td>
<td data-label="Expected">{{if .Workflow}}Visible text at {{if eq (len .Workflow.Checkpoints) 1}}step 1{{else}}steps {{range $index, $step := .Workflow.Checkpoints}}{{if $index}}, {{end}}{{$step}}{{end}}{{end}}{{else if .Rule}}{{.Rule.ExpectedLabel}}{{else if eq .Kind "build"}}Exit 0{{else}}{{.Expected}}{{end}}</td>
<td data-label="Actual">{{if .Workflow}}<span>{{.Workflow.Matched}} of {{len .Workflow.Checkpoints}} confirmed{{if .Actual}}<br><small>HTTP {{.Actual}}</small>{{end}}</span>{{else if .Rule}}{{.Rule.ObservedLabel}}{{if and .Actual (ne .Actual 200)}} · HTTP {{.Actual}}{{end}}{{else if .ExitCode}}Exit {{.ExitCode}}{{else if .Actual}}{{.Actual}}{{else}}—{{end}}</td>
<td data-label="Time">{{.DurationMS}} ms</td>
<td data-label="Reason"><span>{{if .FailedStep}}Step {{.FailedStep}}<br>{{end}}{{if eq .Code "SCREEN_ERROR"}}The app showed the marked error.<br>{{else if eq .Code "SCREEN_UNSETTLED"}}The expected screen did not settle.<br>{{else if eq .Code "REPLAY_TARGET_CHANGED"}}The recorded control changed. Review it before recording again.<br>{{end}}<code>{{if .Code}}{{.Code}}{{else}}—{{end}}</code></span></td>
</tr>{{end}}</tbody></table></section>
<p>Run <code>{{.RunID}}</code></p>
<p>Plan SHA-256 <code>{{.Hash}}</code></p>
{{end}}
<footer><span>Verdict applies only to the checks shown.</span><span>BrewQA {{.EngineVersion}}</span></footer>
</main></body></html>`))
