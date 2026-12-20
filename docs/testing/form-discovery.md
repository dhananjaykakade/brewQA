# Find the fields on a screen

Say you want to check a long application form. Ask the person running BrewQA to open a safe local copy of that screen and list its fields. You do not have to know their names or count them first. Review what the browser could see before deciding which answers or actions to test.

## Try it on a sample

[Build the CLI](../../engine/README.md) and run the commands from the BrewQA repository root. On Windows use `engine/bin/brewqa.exe`. Start a disposable page in one terminal.

```sh
node fixtures/browser/serve.mjs clean
```

In another terminal review the [sample plan](../../fixtures/browser/inspect-options.json). It requests one local page audit with no clicks, screenshots or submissions.

```sh
engine/bin/brewqa plan --root . --plan fixtures/browser/inspect-options.json
```

After checking the origin, path and actions, replace `REVIEWED_SHA256` with the digest from that preview.

```sh
engine/bin/brewqa test --root . --plan fixtures/browser/inspect-options.json --target http://127.0.0.1:4173 --profile americano --browser chrome --approve REVIEWED_SHA256 --forms
```

The sample has a dropdown for the blend and a checkbox for milk. They are standalone controls. Stop the fixture with Ctrl+C.

## Read the inventory

- **Form 1** identifies controls belonging to the same form. **Standalone** means no form owner was found. Fields appear in document order. Their numbers describe one screen and can change when controls appear or disappear.
- **Required** means the screen marks the field as required. An unmarked field can still be required by business rules. **Has input rules** indicates a length, pattern, range or step attribute. A keyboard hint describes the input mode the screen requests. Neither proves that validation works.
- **Check the missing label** means BrewQA could not find a label using its page checks. **Custom** marks a recognized editable area or ARIA widget for manual review. The inventory flags passwords, file controls and some payment and authentication hints. Use synthetic data for every field.
- **Hidden or inactive** includes hidden inputs, collapsed sections and controls excluded from interaction. Visible disabled and read-only controls are listed with their states. **Omitted** counts visible controls beyond the first 256. A page over 5,000 elements stops the audit. Treat any omitted or uninspected fields as gaps.

For a changing form, [try a guided visit](form-journeys.md). The [invoice editor check](../../projects/README.md) observes 26 fields with one line, 32 with two, then 26 after removal. Each task starts fresh and must include the steps needed to reach its own final state.

## Use it on your app

Draft a page check with `brewqa draft --root DIR --target ORIGIN --path /page --audit`. Review the JSON, including any additional literal asset paths needed by the app. Save the plan under the approved root and use the same review and execution sequence as above. The [browser guide](visual-checks.md) covers scope and limits. Only use authorized loopback test environments.

`--forms` works on `test` and `retest` when a selected browser task in versions 1.4 through 1.7 has `audit: true`. It adds no actions. Existing approved steps still run. The browser examines the final state and can also report the state at a failed assertion. Versions 1.5 through 1.7 include the opening screen and changes along the way. For example, a [discount check](business-rules.md#write-your-own-examples) can track the form as you type and separately verify the displayed total. A blocked or interrupted task may have no inventory. A missing inventory is different from zero fields.

With `--json`, look under `forms[taskId]` beside the normal report. Add `--suggest` for invented examples, reasons and questions. The inventory does not copy entered values, option text, labels, page identifiers or input patterns. It is local CLI output and stays out of saved reports, screenshots and MCP responses. Review any separately approved plan inputs and screenshot permissions as usual.

Each observation covers the top-level document. Inspection does not traverse shadow roots or frames, enumerate every conditional branch, infer server rules, fill fields or submit a form. A passing audit covers the approved checks only.
