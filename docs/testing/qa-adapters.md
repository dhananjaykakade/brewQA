# Which check would catch a broken order?

A café worker clicks **Mark as ready**. The receipt changes to **Order delayed**. The page loaded successfully, so a check for an HTTP 200 response passed. Checking the words on screen caught the problem.

Choose the check that matches the promise you made to the user.

| What you want to know              | What to check                                                                         | What can still go wrong                                                       |
| ---------------------------------- | ------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| Can the page open?                 | Check the expected response with Espresso.                                            | The page can show the wrong result.                                           |
| Did the order change?              | Click the button and expect **Order ready** with Americano.                           | The colors or layout can change.                                              |
| Does the receipt still look right? | [Compare a screenshot](visual-checks.md) with a reviewed reference on the same setup. | A font change can flag pixels. Identical pixels cannot prove keyboard access. |
| Can someone use the controls?      | Check names, then use Tab and Enter yourself.                                         | A named button can be unreachable.                                            |
| Have the packages been checked?    | Review a [saved dependency report](security-review.md) for this build.                | A list of packages alone says nothing about current warnings.                 |

## Try the keyboard example

Ask a developer to make the [sample files](#make-the-sample-files) once. Open each file in a fresh browser tab. Start with the page focused and leave the mouse alone.

1. Open `clean.html`. Press **Tab** until **Mark as ready** has focus. Press **Enter**. The heading changes to **Order ready**.
2. Open `keyboard.html`. The same button looks usable, but Tab skips it. Clicking it with a mouse still works. The only change was [`tabindex="-1"`](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Global_attributes/tabindex).
3. Open `message.html` and click the button. The heading says **Order delayed**. This is the problem an exact text check catches.

Both automated accessibility checks missed the keyboard problem. Keep a keyboard walkthrough for important actions. For further guidance, see [W3C’s explanation of what evaluation tools can check](https://www.w3.org/WAI/test-evaluate/tools/selecting/).

## What the comparison found

On 26 December 2026 we ran five trials per case on the same machine. Every trial gave the same outcomes. The counts below describe these specific examples only.

### Accessibility before clicking

We changed one thing at a time in the [sample receipt](../../fixtures/browser/receipt.html). We ran BrewQA’s page audit and a separate [axe-core](https://github.com/dequelabs/axe-core) check on the same six pages.

| Starting screen       | BrewQA audit      | axe-core with default rules            |
| --------------------- | ----------------- | -------------------------------------- |
| Original receipt      | No finding        | No finding                             |
| Empty button          | `UNNAMED_BUTTON`  | `button-name`                          |
| Input without a label | `UNLABELED_FIELD` | `label`                                |
| Missing page language | No finding        | `html-has-lang`                        |
| Faint footer text     | No finding        | `color-contrast` on two pieces of text |
| Tab skips the button  | No finding        | No finding                             |

BrewQA caught two of five changes and axe-core caught four. Neither flagged the original. The separate keyboard check caught the fifth. The original audit took a median **784 ms**. The separate axe-core session took **875 ms** including browser setup and shutdown, with **81 ms** spent inside the scan. The two setups differ, so subtracting these times would give a misleading cost for adding axe-core.

**Decision.** Keep the built-in checks as the default. Use a separate, approved accessibility review for language and contrast, and test the actual keyboard journey. A bundled axe-core check would require another browser script, permission to execute it on an approved page and a plan to review updates. The experiment added no runtime dependency.

### Regression after clicking

We captured the original receipt once per trial after the order was ready. Comparisons allowed zero changed pixels. Both variants still returned HTTP 200.

| Receipt                        | HTTP status alone | Click and check text | Click, check text and compare pixels |
| ------------------------------ | ----------------- | -------------------- | ------------------------------------ |
| Original                       | Pass              | Pass                 | Pass, 0 changed                      |
| Green accent changed to red    | Pass              | Pass                 | `VISUAL_MISMATCH`, 20,709 changed    |
| Heading says **Order delayed** | Pass              | `TEXT_MISMATCH`      | `TEXT_MISMATCH`, 2,580 changed       |

A clean status check took **31 ms**, the text check **766 ms**, a reference capture **914 ms** and a comparison **944 ms**. The wrong message took about **2.75 seconds** to fail the text check. With the screenshot included, the text failure remained the main reason. Check the words first and add a visual comparison when appearance matters. Pixel counts depend on the machine and browser.

### Dependency evidence

These samples use invented data. The [reviewer](../../engine/internal/security/dependencies.go) reads a supplied file locally. No live advisory query, package installation or production scan is part of the measurement.

| Supplied evidence                                                                                                     | Result                   | Median | What to do                                    |
| --------------------------------------------------------------------------------------------------------------------- | ------------------------ | -----: | --------------------------------------------- |
| One declared dependency                                                                                               | `CHECKED`, audit missing | 103 ms | Obtain an approved report for this build.     |
| [npm v2 sample](../../fixtures/security/audit.json) with one high rating                                              | `REVIEW`                 |  28 ms | Check the flagged package privately.          |
| [pnpm summary](../../fixtures/security/pnpm-summary.json) with two of four versions flagged, one high and one unrated | `REVIEW`                 |  28 ms | Review both, including the unrated one.       |
| Same format with zero affected and an empty list                                                                      | `CHECKED`                |  29 ms | Confirm the report date and build identity.   |
| Zero affected but two ratings                                                                                         | `INCOMPLETE`             |  29 ms | Get a consistent report before relying on it. |

The manifest always ran first on a newly built executable. The figures include process startup and exclude generating reports. They cannot establish which format is faster to parse. A [separate npm audit](https://docs.npmjs.com/cli/v11/commands/npm-audit/) can send dependency information to a registry. Only use an approved collection process.

### Cross-check on local project copies

We ran five [project profiles](../../projects/README.md#local-verification-record) with invented answers. Eleven expected cases passed and all five deliberate problems were caught.

- **Get Invoice** `2b99885` confirmed seven cases. Adding one line changed the visible field count from 26 to 32. Removing it returned the count to 26. Discounts of 10% and 100% gave the expected totals. The validator rejected 100.01%. The workflow stopped on the intended warning at step 9.
- **Evolve AI** `cada16b` confirmed four cases. The student form distinguished blank, malformed and corrected input. We left the password empty and rehearsed submission locally. The exam check matched the confirmation and caught the intended error at step 1.

We also ran five axe-core naming rules on the initial editor and student form copies. Chrome showed 26 visible fields with 11 collapsed in the editor and three visible fields in the student form. The applicable naming rules returned no violations or incomplete results. This small review covered the starting controls only. It did not exercise either hosted app, save an invoice, create an account or submit an exam.

## Repeat the comparison

From the repository root, use the [development tools](../../INSTRUCTIONS.md) and an installed Chrome, Chromium or Edge. Review the [comparison script](../../benchmarks/adapters.mjs) first. Only run the command if you approve temporary screenshots of the sample receipt.

```sh
pnpm --silent benchmark:adapters --browser chrome --allow-screenshots
```

The command accepts only the browser choice and explicit screenshot permission. It builds the current CLI into a private temporary folder. The only test page is `GET /receipt` on a new loopback port. The script checks the receipt and [plan](../../packages/contracts/examples/americano-visual.v1.4.json) against known digests, compares each plan preview with the intended steps and approves that exact plan. The audit has no click or screenshot permission. The server closes and the temporary files are removed before a completed report is printed.

Read `changesWithoutFindings` first. For example, `http/message` means the changed order still passed the HTTP check. Each row in `results` gives the check, outcome, milliseconds and child exit code. `auditMissing` distinguishes the inventory from a supplied report. An expected mismatch (1), incomplete report (2) or warning (3) is part of a successful experiment. An unexpected result, changed fixture, missing permission or unavailable browser stops the command without a complete report.

### Make the sample files

This optional command writes the eight invented pages to a new ignored folder, prints its location and leaves the files there for you to open. It starts no browser.

```sh
node --input-type=module -e "import { receipts } from './benchmarks/adapters.mjs'; import { mkdirSync, mkdtempSync, writeFileSync } from 'node:fs'; mkdirSync('.brewqa', { recursive: true }); const dir = mkdtempSync('.brewqa/receipt-'); for (const [name, html] of Object.entries(receipts())) writeFileSync(dir + '/' + name + '.html', html, { flag: 'wx' }); console.log(dir)"
```

### Repeat the independent accessibility check

The `benchmark:adapters` command excludes axe-core, Playwright and both local projects. We used [separately reviewed tools](../engineering/third-party-sources.md#comparing-page-checks) in an offline test setup. We verified the SHA-256 of `axe.min.js` from axe-core 4.14.1 as `29348999450cdf2849a8e70b7912fc2da85a849da39c0d0d5394f51d4a9ed95c` (653,780 bytes).

For each of `clean`, `button`, `field`, `language`, `contrast` and `keyboard`, start a fresh Chrome instance with Playwright 1.62.1. Create an offline page at 1280 × 900 with scale 1, block service workers and abort network requests. Import `receipts` from [adapters.mjs](../../benchmarks/adapters.mjs). Use only those pages and the verified local script with the [axe.run API](https://github.com/dequelabs/axe-core/blob/develop/doc/API.md). No rule required manual classification in these six results.

```js
// Use a fresh offline Playwright page and the reviewed script for each receipt.
// For example, pass receipts().contrast to see the two faint footer spans.
async function checkNamesAndContrast(page, html, axeSource) {
  await page.setContent(html);
  await page.addScriptTag({ content: axeSource });
  return page.evaluate(async () => {
    await document.fonts.ready;
    const result = await window.axe.run(document);
    return {
      violations: result.violations.map((rule) => [rule.id, rule.nodes.length]),
      incomplete: result.incomplete.map((rule) => rule.id),
    };
  });
}
```

Close the browser after each page. For the keyboard exercise, start fresh without the extra script and press [Tab and Enter](https://playwright.dev/docs/api/class-keyboard#keyboard-press). Check both focus and the heading. The separate project check limited the scan to the mounted form component and the rules `label`, `select-name`, `button-name`, `aria-input-field-name` and `aria-command-name`.

### How we measured

Windows x64, Intel Core i5-11400H, 16 GiB RAM, Chrome 159.0.8154.113, Node 24.22.1 and Go 1.26.12. We left system caches intact. The engine came from `b7829e8`.

- Five independent invocations completed **105 timed cases**. Each timed call includes CLI startup through exit, with browser startup and evidence saving where requested. The build, fixture setup, separate plan previews and final folder removal are outside the timer.
- The **30 independent axe-core sessions** include Chrome launch, loading HTML directly, script injection, analysis and shutdown. The Node process was already running. No HTTP server was involved.
- The [standard benchmark](../../benchmarks/README.md) has different cold and warm groups. These small samples compare the practical cost of checking one receipt. They set no performance target for another machine or app.

<details>
<summary>All five timings per case, in milliseconds, including expected failures</summary>

| Check            | Trial 1 | Trial 2 | Trial 3 | Trial 4 | Trial 5 |  Median |
| ---------------- | ------: | ------: | ------: | ------: | ------: | ------: |
| `manifest`       |   97.75 |   97.75 |  124.31 |  111.42 |  103.40 |  103.40 |
| `npm`            |   28.01 |   28.18 |   31.26 |   33.00 |   28.36 |   28.36 |
| `pnpm`           |   28.26 |   28.26 |   28.27 |   31.34 |   27.84 |   28.26 |
| `clear`          |   29.42 |   28.51 |   28.83 |   28.68 |   27.79 |   28.68 |
| `inconsistent`   |   30.95 |   28.67 |   29.87 |   28.98 |   27.33 |   28.98 |
| `audit/clean`    |  733.35 |  737.69 |  882.48 |  806.09 |  783.99 |  783.99 |
| `audit/button`   |  749.72 | 1092.99 |  762.31 |  843.86 |  767.19 |  767.19 |
| `audit/field`    |  767.65 |  767.85 |  742.79 |  810.93 |  793.67 |  767.85 |
| `audit/language` |  776.64 |  799.76 |  765.31 |  768.20 |  756.98 |  768.20 |
| `audit/contrast` |  860.81 |  879.15 |  780.91 |  774.04 |  735.49 |  780.91 |
| `audit/keyboard` |  737.70 |  776.21 |  754.59 |  852.26 |  705.21 |  754.59 |
| `axe/clean`      |  906.35 |  813.03 |  823.82 |  875.46 |  875.15 |  875.15 |
| `axe/button`     |  858.72 |  846.32 | 1185.22 |  992.64 |  877.92 |  877.92 |
| `axe/field`      |  833.74 |  845.67 |  951.33 |  966.65 |  935.58 |  935.58 |
| `axe/language`   |  823.02 |  836.20 |  833.53 |  825.11 |  824.81 |  825.11 |
| `axe/contrast`   |  866.16 |  817.18 |  917.22 |  822.19 |  785.67 |  822.19 |
| `axe/keyboard`   |  864.96 |  855.54 |  894.60 |  854.93 |  800.49 |  855.54 |
| `capture/clean`  |  843.15 |  933.18 | 1272.91 |  914.27 |  912.70 |  914.27 |
| `http/clean`     |   31.95 |   38.76 |   30.32 |   30.72 |   30.98 |   30.98 |
| `http/color`     |   28.50 |   29.05 |   28.08 |   33.73 |   32.23 |   29.05 |
| `http/message`   |   27.40 |   30.29 |   30.24 |   30.53 |   26.86 |   30.24 |
| `text/clean`     |  705.43 |  786.01 |  779.07 |  765.77 |  764.53 |  765.77 |
| `text/color`     |  726.85 |  753.17 |  726.81 | 1131.11 |  699.84 |  726.85 |
| `text/message`   | 2724.61 | 2810.68 | 2782.31 | 2747.73 | 2688.52 | 2747.73 |
| `pixels/clean`   | 1105.45 |  944.16 |  924.24 |  978.11 |  912.75 |  944.16 |
| `pixels/color`   |  932.45 |  984.13 |  963.89 |  961.99 | 1368.18 |  963.89 |
| `pixels/message` | 2864.02 | 2939.19 | 2937.42 | 2944.40 | 2882.57 | 2937.42 |

</details>
