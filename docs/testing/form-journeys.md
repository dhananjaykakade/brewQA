# Test a form that changes as you answer

A visitor wants tickets for a coffee tasting. Choosing **Collect at the counter** needs no email. Choosing **Send by email** should reveal a required address. If the visitor goes back from the review screen, the address should still be there.

Give the person running BrewQA the expected behavior in your own words. For example, “Try an empty address and then a bad one. Fix it, go forward and back, and check that I don't have to type it again. Show me the practice confirmation. Do not send a booking.”

## Start with the questions

The local runner needs an approved plan. Ask for a first look without clicks or typing. You can do this yourself with the [sample page](../../fixtures/browser/tasting.html) and [inspection plan](../../fixtures/browser/inspect-tasting.json). Build the [CLI](../../engine/README.md), then run these commands from the repository root. On Windows use `engine/bin/brewqa.exe`.

1. Start the practice page in a terminal and leave it running.

   ```sh
   node fixtures/browser/serve.mjs clean
   ```

2. In another terminal, preview the visit. Check that the only page is `/tasting` at the local address below. There should be no steps or screenshots.

   ```sh
   engine/bin/brewqa plan --root . --plan fixtures/browser/inspect-tasting.json
   ```

3. If this is the visit you intended, replace `REVIEWED_SHA256` with the fingerprint you just reviewed. Use an installed Chrome, Chromium or Edge browser.

   ```sh
   engine/bin/brewqa test --root . --plan fixtures/browser/inspect-tasting.json --target http://127.0.0.1:4173 --profile americano --browser chrome --approve REVIEWED_SHA256 --suggest
   ```

You should see two visible fields and one hidden field. The number box accepts 2, 4 or 6 guests. BrewQA proposes **2** because it fits the range and step. For the list it asks **which choice to make and what should appear next**. You decide whether to cover collection, email or both.

| What you see                                          | What to do                                                                                                                     |
| ----------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| An invented value with a reason                       | Check that it makes sense for your scenario. A correctly formatted address like `sam@example.test` cannot prove mail delivery. |
| A question about a choice, unfamiliar field or format | Describe the expected answer and next screen. If the rule is unknown, ask the form owner before preparing a step.              |
| A password, file or other private control             | Skip it or agree on a separate safe test with the owner. Never paste credentials, customer records or real documents.          |
| A disabled or read-only field                         | Leave it alone. Decide what should make it available, if anything.                                                             |
| A missing field or incomplete list                    | Check if a prior answer reveals it. A missing observation does not mean the page had no fields.                                |

`--suggest` includes [field discovery](form-discovery.md). Suggestions never become input automatically. A reviewed plan can already contain actions, so read it before running it. To use an example, place the approved answer in a separate step, review the new fingerprint and run that plan explicitly.

## Follow the visitor through the form

Preview the [two practice checks](../../packages/contracts/examples/americano-forms.v1.5.json). This plan has a new fingerprint.

```sh
engine/bin/brewqa plan --root . --plan packages/contracts/examples/americano-forms.v1.5.json
```

- **delivery** checks that email starts hidden. Email delivery reveals a required field. Leaving it empty and typing `sam` should produce different browser errors. Switching back to collection should hide it again.
- **confirmation** uses an invented address, checks the review text, goes Back, verifies the address and returns to review. The last action rehearses a local Submit event and checks for **Sample confirmed**.

Only proceed if the complete plan and the local rehearsal are approved. Replace the placeholder with the **second** fingerprint. An approved plan containing a selected `submit` step also needs `--allow-submit`. Without it the runner stops before the first page request.

```sh
engine/bin/brewqa test --root . --plan packages/contracts/examples/americano-forms.v1.5.json --target http://127.0.0.1:4173 --profile americano --browser chrome --approve REVIEWED_SHA256 --suggest --allow-submit
```

Read the output in order. **In view #3** identifies the email box on this page. **Left view #3** means it disappeared from view. The same number on Back identifies the same control. A replacement control gets a new number, even in the same position. A new page starts numbering again. The confirmation can have zero visible fields and still have a full history.

To stop before submission, preview and approve a separate plan containing just the `delivery` task. Omit `--allow-submit`. When finished, stop the practice server with Ctrl+C.

## What the checks mean

| Action              | Example of the expected result                                                                                                                                                                       |
| ------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `select` or `click` | Choose email or use an ordinary Next or Back button. Pair each change with a check of its effect.                                                                                                    |
| `toggle`            | Open or close a native details section by its summary. Check a control inside it.                                                                                                                    |
| `expectHidden`      | A known field is present but hidden. A misspelled or missing test identifier fails.                                                                                                                  |
| `expectRequired`    | The visible control has a required marker when the expected value is `"true"`. An application may enforce additional rules.                                                                          |
| `expectValidity`    | Use `valueMissing` for a blank required field, `typeMismatch` for a malformed email or `invalid` for a browser error or an app's `aria-invalid="true"` marker. Check `valid` again after correction. |
| `expectValue`       | Verify a reviewed answer survived Back. The field number by itself cannot prove that.                                                                                                                |
| `submit`            | A named submit control belongs to a form that passes native validation. The page's local handler can run. Always check the visible outcome afterward.                                                |

A failed assertion points to a step. Two HTTP 200s mean the page opened successfully. A later action can still fail. `FORM_INVALID` means the browser rejected the form before rehearsal. `VALIDITY_MISMATCH` means the observed state differed from the planned rule. A successful test of a bad email means the expected rejection was observed.

## What stays local and what remains untested

- Use only trusted, disposable loopback pages. The runner dispatches a [cancellable local event](https://developer.mozilla.org/en-US/docs/Web/API/SubmitEvent/SubmitEvent) after native checks. It never initiates a native form submission. Page code can react to that event. Browser traffic remains restricted to reviewed GETs. This cannot establish that a server accepted or saved an order.
- The [suggestion code](../../engine/internal/browser/suggestions.go) tries a short, fixed list on a separate input using [browser constraints](https://developer.mozilla.org/en-US/docs/Web/HTML/Guides/Constraint_validation). It checks lengths separately. Patterns, lists and unknown purposes need guidance. Detection of private fields is best effort. Versions 1.5 through 1.7 can type into eligible text, search, email, URL and number inputs and text areas. A suggested date, time or color is for manual review. Use [rule examples](business-rules.md) to compare a known limit or displayed amount. Custom widgets and account flows need separate tests.
- Use `--forms` for history without suggestions. With `--json`, `forms[taskId].changes` starts at step zero. It lists added, removed and changed controls. `invalid` records an error flag without copying the message. A partial comparison cannot establish what disappeared. The final inventory lists at most 256 visible controls. Audits stop above 5,000 elements. The runner samples after reviewed steps and cannot see every short-lived state. Add an explicit assertion for any important change.
- The inventory, examples and questions appear only in local CLI output. A reviewed plan itself contains the intended inputs. Use synthetic data and protect previews. With `--save` the normal report can be retested. Request the inventory again and grant submission again if a selected task or prerequisite needs it. A blocked or interrupted task may have only an earlier screen.
- In the [local project checks](../../projects/README.md#local-verification-record), Get Invoice exposes optional controls and repeating rows. Evolve AI flags empty inputs and clears the corrected email error while the password remains empty. Neither check uses a real account or production service.
