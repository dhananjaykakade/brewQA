package security

import (
	"encoding/json"
	"fmt"
)

// controls reads only numeric summaries from an isolated test. For example,
// a missing access check leaves the query and rate observations visible.
func (r *Report) controls(file int, data []byte, expected Expectations) {
	obs := document(data)
	for key := range obs {
		switch key {
		case "schemaVersion", "query", "authorization", "rateLimit":
		default:
			obs = nil
		}
	}
	if obs.number("schemaVersion") != 1 {
		r.missing(file, "controls", "The isolated test summary is missing, ambiguous or unsupported.",
			"Export version 1 observations with only query, authorization and rateLimit sections. Leave out raw test data.")
		return
	}
	r.query(file, fields(obs["query"]))
	r.authorization(file, fields(obs["authorization"]), expected.Access)
	r.rate(file, fields(obs["rateLimit"]), expected.Limit)
}

// query compares one operation across distinct synthetic inputs. Reusing a
// statement template with separately bound values is evidence for that operation.
func (r *Report) query(file int, q object) {
	samples, distinct := q.number("samples"), q.number("distinctInputs")
	bound, templates, literals := q.number("boundSamples"), q.number("distinctTemplates"), q.number("literalOccurrences")
	if len(q) != 5 || samples < 2 || distinct < 2 || distinct > samples || bound < 0 || bound > samples ||
		templates < 1 || templates > samples || literals < 0 {
		r.missing(file, "query", "There is too little consistent evidence about how database values were supplied.",
			"Observe one query with two different invented values. Count statement templates and separately bound values without saving query text.")
		return
	}
	c := Check{File: file, Area: "query", Status: Checked}
	if bound == samples && templates == 1 && literals == 0 {
		c.Evidence = fmt.Sprintf("All %d calls used one query template. The database received %d distinct test values separately. None appeared in the query text.", samples, distinct)
	} else {
		c.Status = Review
		c.Severity = "high"
		c.Evidence = fmt.Sprintf("We could not confirm that the database kept the supplied values separate from its instructions. %d of %d calls passed the value separately. Distinct inputs %d, query templates %d, values seen in the query text %d.",
			bound, samples, distinct, templates, literals)
		c.Fix = "Have a developer check this operation and pass values separately using the database driver's parameter binding."
		c.Verify = "Repeat with distinct test values. Confirm one template, every value bound and no test value in the statement text."
	}
	r.add(c)
}

// authorization compares one operation under the chosen policy. For example,
// permission to enter an admin screen says nothing about document ownership.
// A mismatched set of identities can never complete a comparison.
func (r *Report) authorization(file int, a object, policy string) {
	allowed, denied, anonymous := a.number("owner"), a.number("other"), a.number("anonymous")
	who, peer := "the owner", "another user"
	next := "Use the same private test record for its owner, another user and a signed-out visitor."
	if policy == "admin" {
		allowed, denied = a.number("admin"), a.number("member")
		who, peer = "the administrator", "a regular member"
		next = "Use the same administrator-only operation for an administrator, a regular member and a signed-out visitor."
	}
	unexpectedAccess := denied >= 200 && denied < 300 || anonymous >= 200 && anonymous < 300
	c := Check{File: file, Area: "authorization", Status: Checked}
	if len(a) != 3 || !readStatus(allowed) || !readStatus(denied) || !readStatus(anonymous) {
		r.missing(file, "authorization", "The three access outcomes could not be compared.",
			next+" Check --access, redirects and server errors.")
		if !unexpectedAccess {
			return
		}
		c.Evidence = "The full access comparison is incomplete."
	} else {
		c.Evidence = fmt.Sprintf("Responses were %d for %s, %d for %s and %d when signed out.", allowed, who, denied, peer, anonymous)
	}
	switch {
	case unexpectedAccess:
		c.Status, c.Severity = Review, "high"
		c.Evidence = "Someone besides " + who + " received a success response. " + c.Evidence
		c.Fix = "Check the server's permission decision and confirm the three test identities are separate."
	case allowed != 200 || denied == 401 || anonymous == 404:
		c.Status, c.Severity = Review, "moderate"
		reason := "The expected access decisions could not be confirmed."
		if allowed >= 400 {
			reason = "The owner could not open their record."
			if policy == "admin" {
				reason = "The administrator could not use the restricted operation."
			}
		}
		c.Evidence = reason + " " + c.Evidence
		c.Fix = "Check sign-in and compare the observed responses with the app's access policy."
	default:
		c.Evidence = "Only " + who + " received a success response. " + c.Evidence
	}
	if c.Status == Review {
		c.Verify = "Repeat locally. Expect 200 for " + who + ", 403 or 404 for " + peer + " and 401 or 403 when signed out."
	}
	r.add(c)
}

// readStatus limits this comparison to success and explicit access outcomes.
// A redirect or an unavailable server cannot stand in for an access decision.
func readStatus(status int) bool {
	return status >= 200 && status < 300 || status == 401 || status == 403 || status == 404
}

// rate compares a short sequence to the operator's stated allowance. For a
// limit of two, expect two successes, one refusal and success after reset.
func (r *Report) rate(file int, a object, limit int) {
	if a == nil {
		r.missing(file, "rateLimit", "The rate-limit observations are missing or unreadable.",
			"Collect the responses within one test window and after reset, then supply the expected allowance with --limit.")
		return
	}
	if limit == 0 {
		r.missing(file, "rateLimit", "The expected request allowance was not supplied.",
			"Confirm the intended allowance with the application owner and pass --limit from 1 to 100.")
		return
	}
	reset := a.number("afterReset")
	var statuses []int
	if len(a) != 2 || json.Unmarshal(a["statuses"], &statuses) != nil || len(statuses) != limit+1 ||
		!validRateOutcomes(statuses, reset) {
		r.missing(file, "rateLimit", fmt.Sprintf("Expected %d results in one test window and one after reset.", limit+1),
			"Use an isolated counter and test clock. Record only normal successes and rate-limit responses.")
		return
	}
	accepted := 0
	for _, status := range statuses[:limit] {
		if status == 200 {
			accepted++
		}
	}
	c := Check{File: file, Area: "rateLimit", Status: Checked, Evidence: fmt.Sprintf(
		"%d of the %d allowed requests succeeded. Next response %d, after reset %d.",
		accepted, limit, statuses[limit], reset)}
	if accepted != limit || statuses[limit] != 429 || reset != 200 {
		c.Status = Review
		c.Severity = "moderate"
		switch {
		case statuses[limit] == 200:
			c.Evidence = "The extra request was allowed. " + c.Evidence
		case accepted < limit:
			c.Evidence = "A request was blocked too early. " + c.Evidence
		default:
			c.Evidence = "Requests stayed blocked after the allowance should have reset. " + c.Evidence
		}
		c.Fix = "Check the configured allowance, the counter for this test identity and when its window resets."
		c.Verify = "Repeat with a test clock. Expect 200 through the allowance, then 429, then 200 after reset."
	} else {
		c.Evidence = "The extra request was blocked and access returned after reset. " + c.Evidence
	}
	r.add(c)
}

// validRateOutcomes recognizes only the two outcomes of the isolated counter.
// For example, an unrelated 500 cannot count as a refusal.
func validRateOutcomes(statuses []int, reset int) bool {
	for _, status := range statuses {
		if status != 200 && status != 429 {
			return false
		}
	}
	return reset == 200 || reset == 429
}
