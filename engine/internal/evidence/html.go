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
th,td{padding:.85rem 1rem}thead{background:#ebe7de;color:#51493e;font-size:.85rem}
tbody tr{border-top:1px solid #eeeae3}td{white-space:nowrap}code{overflow-wrap:anywhere}
[data-outcome]{color:#794508;font-weight:650}[data-outcome=PASS]{color:#15603e}[data-outcome=FAIL],[data-outcome=ERROR]{color:#ab2621}
footer{font-size:.875rem;margin-top:2rem}small{font-weight:400;color:#655c53}
</style></head>
<body><main>
<header><strong>BrewQA / {{if and .Report.Results (or (index .Report.Results 0).Kind (index .Report.Results 0).Browser)}}Americano{{else}}Espresso{{end}}</strong><time>{{.StartedAt.Format "2006-01-02 15:04:05 UTC"}}</time></header>
{{with .Report}}
<h1>{{.Verdict}}</h1>
<p>Plan <code>{{.PlanID}}</code> · {{len .Results}} of {{.TotalTasks}} checks in scope</p>
{{if .RetestOf}}<p>Retest of <code>{{.RetestOf}}</code></p>
<p>Selected {{range .Selected}}<code>{{.}}</code> {{end}} and their prerequisites. Other checks were not rerun.</p>{{end}}
<section aria-label="Check results"><table>
<thead><tr><th>Check</th><th>Outcome</th><th>Expected</th><th>Received</th><th>Time</th><th>Reason</th></tr></thead>
<tbody>{{range .Results}}<tr>
<th scope="row"><code>{{.ID}}</code><br><small>{{if .Required}}Required{{else}}Optional{{end}}{{if .Kind}} · {{.Kind}}{{end}}{{if .Browser}} · {{.Browser}}{{if .Steps}} · {{.Steps}} steps{{end}}{{if .Audit}} · Page checks{{end}}{{end}}</small>
{{with .Rule}}<br><small>{{.Case}} case</small>{{end}}
{{range .Issues}}<br><code>{{.Code}}</code> × {{.Count}}{{end}}
{{if and .Capture (not .Visual)}}<br><small>Screenshot unavailable</small>{{end}}
{{with .Visual}}<br><a href="shot-{{.SHA256}}.png">Screenshot</a>
{{if .DiffSHA256}} · <a href="diff-{{.DiffSHA256}}.png">Difference map</a>{{end}}
{{if .ChangedPixels}}<br><small>{{.ChangedPixels}} changed pixels · limit {{.MaxChangedPixels}}</small>{{end}}
{{end}}</th>
<td data-outcome="{{.Outcome}}">{{.Outcome}}</td><td>{{if .Rule}}{{.Rule.ExpectedLabel}}{{else if eq .Kind "build"}}Exit 0{{else}}{{.Expected}}{{end}}</td>
<td>{{if .Rule}}{{.Rule.ObservedLabel}}{{if and .Actual (ne .Actual 200)}} · HTTP {{.Actual}}{{end}}{{else if .ExitCode}}Exit {{.ExitCode}}{{else if .Actual}}{{.Actual}}{{else}}—{{end}}</td><td>{{.DurationMS}} ms</td><td>{{if .FailedStep}}Step {{.FailedStep}} · {{end}}<code>{{if .Code}}{{.Code}}{{else}}—{{end}}</code></td>
</tr>{{end}}</tbody></table></section>
<p>Run <code>{{.RunID}}</code></p>
<p>Plan SHA-256 <code>{{.Hash}}</code></p>
{{end}}
<footer><span>Verdict applies only to the checks shown.</span><span>BrewQA {{.EngineVersion}}</span></footer>
</main></body></html>`))
