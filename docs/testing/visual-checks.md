# Visual checks and assistant drafts

Use a disposable local app and synthetic content. The [receipt fixture](../../fixtures/browser/receipt.html) runs entirely on loopback. The [1.4 plan](../../packages/contracts/examples/americano-visual.v1.4.json) clicks a button, verifies the order state, checks the rendered page and requests a screenshot. It never takes a payment.

## Capture a reference

Build the [native CLI](../../engine/README.md) and use a supported installation of Chrome, Chromium or Edge. Run all commands below from the repository root. On Windows use `engine/bin/brewqa.exe`. In terminal one start the fixture.

```sh
node fixtures/browser/serve.mjs clean
```

In terminal two, preview the plan. Review its origin, interaction, assertion, image permission and deadline.

```sh
engine/bin/brewqa plan --root . --plan packages/contracts/examples/americano-visual.v1.4.json
```

If approved, replace `CAPTURE_DIGEST` with the printed plan SHA-256. Use the same browser for every run.

```sh
engine/bin/brewqa test --root . --plan packages/contracts/examples/americano-visual.v1.4.json --target http://127.0.0.1:4173 --profile americano --browser chrome --approve CAPTURE_DIGEST --allow-screenshots --save
```

Open the printed HTML report and follow **Screenshot**. Confirm the green receipt shows **Order ready**. Use the run ID and the 64-character image hash in the filename `shot-IMAGE_HASH.png`. The image hash is distinct from the plan digest. Capture records evidence only. It never updates an existing reference or claims that two images match.

## Reproduce a regression

Save a separate copy of the reviewed plan as `.brewqa/compare.json`. Keep the same plan ID and task ID. Replace only the task's `visual` object with the following values. Substitute the previous run ID and PNG hash.

```json
{
  "mode": "compare",
  "baselineRun": "RUN_ID",
  "sha256": "IMAGE_HASH",
  "maxChangedPixels": 0
}
```

Stop the fixture with Ctrl+C. Start `node fixtures/browser/serve.mjs buggy` in terminal one. This version changes the receipt colors while keeping its text intact. Preview the comparison in terminal two and review the new digest. If approved, run the second command with that digest.

```sh
engine/bin/brewqa plan --root . --plan .brewqa/compare.json
engine/bin/brewqa test --root . --plan .brewqa/compare.json --target http://127.0.0.1:4173 --profile americano --browser chrome --approve COMPARISON_DIGEST --allow-screenshots --save
```

Expect exit 1 and `VISUAL_MISMATCH`. Inspect `report.html` under the new run. The difference map marks pixels that changed in coral, with unchanged pixels in charcoal. The [web viewer](../../apps/web/README.md) also opens the summary and independently selected PNGs locally. It checks file size, format, dimensions and digest. Keep the original files together.

Stop the buggy service and start the clean version again. Replace `FAILED_RUN_ID` with the comparison run ID. Use the same comparison digest. A clean retest should show zero changed pixels. Stop the fixture when done.

```sh
engine/bin/brewqa retest --root . --plan .brewqa/compare.json --target http://127.0.0.1:4173 --profile americano --browser chrome --approve COMPARISON_DIGEST --allow-screenshots --save --run FAILED_RUN_ID --only receipt
```

## How the check works

- Only 1.4 browser tasks accept `audit: true` or a `visual` object. Either can run alone without interactions. If steps are present, the last one must remain an assertion. The runner inspects the final page at the current scroll position. It attempts capture on a failed element assertion when a usable page remains. Early navigation, policy, process or timeout errors can leave no image.
- The viewport is 1280 × 900 at device scale 1. The browser waits for document fonts and a paint, pauses available animations for capture and hides standard form controls and editable elements. Dynamic content, mirrored text, custom controls, canvases, shadow trees and personal information can remain visible. Use synthetic pages only. Never treat this as complete redaction.
- Identical pixels cost zero. A difference in any RGB channel counts once. The allowable count is an explicit integer from 0 through 115200. Equal to the limit passes. Any change produces a difference map. The map contains only the change mask. Pin browser version, fonts, OS and fixture data for reproducible comparisons.
- The baseline must be a PNG of at most 5 MiB from a passing browser task in a completed saved run with the same plan ID, task ID and browser. BrewQA rechecks the digest before execution. A missing, altered or incompatible reference blocks the job. A checksum alone cannot establish who produced a file. Review the reference visually before approving its hash.
- `--allow-screenshots` and `--save` are both required. Keep the ignored `.brewqa/runs/` folders private. Delete obsolete runs manually after confirming no comparison or retest still depends on them. The browser never uploads a PNG to an assistant or the website. Review every screenshot before sharing it.

## Automatic page findings

An explicit `audit: true` checks the final document without following additional links. Only fixed codes and counts are returned. A finding fails the page check with `DOM_ISSUES` unless an earlier assertion already failed. The first failed browser step remains visible. Pages over 5000 elements stop with `DOM_LIMIT`. These checks are heuristics and cannot certify accessibility or full visual coverage.

| Code                | What to inspect                                                             |
| ------------------- | --------------------------------------------------------------------------- |
| DUPLICATE_ID        | Repeated HTML IDs that can break label and element references               |
| MISSING_IMAGE_ALT   | Visible images without an alternative label or decorative marker            |
| BROKEN_IMAGE        | Completed images with a source and no decoded width                         |
| UNLABELED_FIELD     | Visible inputs, selects and text areas without a detected label             |
| UNNAMED_BUTTON      | Visible buttons without detected text, image description or accessible name |
| HORIZONTAL_OVERFLOW | A document wider than the viewport by more than one CSS pixel               |

## Generate a plan with an assistant

Use the [local MCP configuration](../../plugins/README.md) in inspection mode. In hosts with prompt support choose `brewqa_generate_plan`, give the loopback target and describe the goal without credentials. In any supported host ask the assistant directly.

> Use BrewQA to inspect this project. Propose tests for the home page and docs at http://127.0.0.1:3000. Check for HTTP 200 and page defects. Show the plan and missing coverage. Stop before writing files or executing.

The assistant uses `brewqa_discover`, chooses one package and supplies grounded checks to `brewqa_draft`. A possible tool input for a Next.js package follows.

```json
{
  "target": "http://127.0.0.1:3000",
  "package": "apps/web",
  "checks": [
    { "path": "/", "status": 200 },
    { "path": "/docs", "status": 200, "audit": true }
  ]
}
```

The existing assistant interprets the goal. BrewQA validates and normalizes its proposal without a second provider or model key. A draft can include bounded browser steps, literal asset paths, an audit and optional capture. Only static discovered page paths in that package are eligible. Dynamic routes, APIs, login, commands and writes require separate manual planning. Supply reviewed scripts and styles under `assets` for browser checks that need them. The draft never guesses selectors, grants permissions or executes the app.

Without an assistant, the CLI can propose a deterministic HTTP 200 plan for static pages. Add `--audit` or `--capture` to propose browser checks. Limit scope with repeatable `--path` flags. The maximum is 16 total tasks including four browser tasks. The CLI rejects excess scope.

```sh
engine/bin/brewqa draft --root . --package apps/web --target http://127.0.0.1:3000 --path / --path /docs
```

The default output is the JSON plan. With `--json`, the document is under `review.plan` alongside the digest and execution order. After review, save just the plan under the approved root, run `brewqa plan` against that file and independently approve its digest and actions. Do not use a draft as evidence that any page passed.
