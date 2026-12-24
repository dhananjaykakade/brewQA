# Connect a project for one run

Use a local test copy with invented data. The [dashboard](../../apps/web/README.md#testing-dashboard) helps you pick a check. The private review on the test computer shows the real folder, address and instructions. You can use it without signing in, uploading a file or copying a fingerprint.

## Try it before using your project

1. [Set up BrewQA](../../README.md) and run `pnpm dev` in the BrewQA folder. Check that your own preview is on `http://127.0.0.1:3000`. If that port belongs to another app, stop and verify the address first.
2. In a second terminal in the BrewQA folder, run the command below. It reads the [two-page plan](../../packages/contracts/examples/espresso-dependencies.v1.json) without visiting those pages.
3. Open the private link printed by the command on this computer. Keep the terminal open. The link gives access to this decision. Keep it out of chats, recordings and shared logs.
4. Expect the BrewQA folder and the local test address above. The home page should open. The missing page should return 404. Choose **Cancel**. No test or report should appear.
5. Run the same command again for a fresh link. Choose **Visit the listed pages** and **Approve and run**. Leave saving off. Return to the terminal and look for two `PASS` lines. The missing page passed because you expected it to be missing.

```sh
go -C engine run ./cmd/brewqa connect --root .. --plan packages/contracts/examples/espresso-dependencies.v1.json --target http://127.0.0.1:3000
```

The private review has its own temporary port. It is separate from the test address shown under **Local test app**. You have five minutes to make one decision. Closing the tab leaves the invitation open until it expires. Choose **Cancel** or press **Ctrl+C** in the terminal to end it immediately.

## Use your own project

Ask a teammate to prepare a test copy and a reviewed plan. A plan names the exact pages, actions and expected results. A dashboard checklist can help describe these but cannot supply approval.

> I want to check the invoice total without saving an invoice. Please start our local test copy with invented data, prepare the check and open the review on this computer. Two $20 items with 10% off should total $36.

For a teammate using the [built CLI](../../engine/README.md), an example for an already running browser test is below. Replace the sample folder, plan and address with the agreed values. The plan path is relative to the test folder. The address, including the port, must match the plan. A loopback address alone does not tell you whether the app uses a live database. Verify isolation first.

```sh
brewqa connect --root "./Invoice practice" --plan checks/discount.json --target http://127.0.0.1:4174 --browser chrome
```

Use `chrome`, `chromium` or `edge` for a browser visit. Omit `--browser` for a page status check. Review the control names, values, expectations and stopping conditions. If the folder or any step is unfamiliar, cancel and ask for a correction.

| Choice                      | Example and effect                                                                                               |
| --------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| Visit the listed pages      | Read only the approved paths and assets on the displayed local app. Even opening a page can change data.         |
| Use a fresh browser session | Fill the invoice quantity and compare the total in a disposable profile.                                         |
| Rehearse form submission    | Trigger local validation in the Evolve AI form. A page handler can run, but the browser blocks the form request. |
| Take screenshots            | Capture the reviewed page. Images can contain sensitive details.                                                 |
| Save a local report         | Write under `.brewqa/runs` in the test folder. This is optional unless the plan takes screenshots.               |

Only relevant choices appear. None are preselected. A plan that takes screenshots needs both capture and saving. Open a saved run’s `report.html` locally or select its `summary.json` in the [report viewer](../../apps/web/README.md). Keep private links, plans and images on the test computer.

## Retest a saved check

Suppose a shop should show “Decaf with milk”. The page loads and the drink name looks right, but a warning also says “Milk is unavailable”. The [order check](rendered-workflows.md) stops at step 7. The website has a practice version under **Reports → Try a failed order → See the fix**. It needs no files or installation.

For your own test, use a trusted, isolated copy. Keep the original plan and its saved run folder together on the test computer.

1. Open **Reports → Choose file** and select the earlier `.brewqa/runs/RUN_ID/summary.json`. Check **Expected** and **Actual**. For a form, an invalid answer can pass when the form rejects it as expected.
2. Expand **How to retest a check**. Choose the check and read the request. **Copy request** gives you a message for a trusted teammate. The message contains the plan name, check name and run ID. You decide whether to send it.
3. After the repair, have the teammate start the same test app at the same local address. Ask for a new private review. Check the earlier run ID, the steps that will repeat and the requested access. Choose **Cancel** if anything looks wrong.
4. To keep a comparison, select **Save a local report** before approving. The runner gives the retest its own folder and preserves the earlier one.
5. On the earlier result choose **Compare a retest** and open the new summary. If the newer file is already open, choose **Compare reports** and select its direct predecessor. The earlier result, expectation and new result appear together.

**Read the scope before declaring success.** For example, a corrected invoice total can pass while a separate discount issue still needs work. **Still unverified** lists earlier problems outside this retest. Return to the earlier report to repeat those checks. A comparison covers two linked runs at a time.

### For the person preparing the retest

For the [broken café example](rendered-workflows.md#try-the-failure-and-the-fix), keep the failed run ID. Start the corrected shop in the same folder at the same address. From the BrewQA root, replace `RUN_ID` below with the saved ID from that test computer.

```sh
go -C engine run ./cmd/brewqa connect --root .. --plan packages/contracts/examples/americano-workflow.v1.7.json --target http://127.0.0.1:4173 --browser chrome --run RUN_ID --only customize
```

Expect four confirmed results after the fix. The first report retains the warning and three confirmations. Repeat `--only` for each additional check you want. BrewQA adds the earlier steps each check depends on, once, in the original order. A retest of a retest can select only checks in its immediate predecessor.

If the plan changed, review it and start a full run. If the viewer rejects a pair, check the IDs in **Run details** and choose the original, unedited summaries. Two independent runs of the same plan do not form a linked pair. Each summary can be up to 64 KiB. The viewer compares saved information and cannot establish who made a file. Only the local runner checks the full plan.

For startup, sign-in, APIs and recorded visits, use the [existing retest command](../../engine/README.md#save-a-run-and-retest-a-fix) with the original scoped options. The public site never runs commands or grants permission.

## If a check stops

- **Wrong folder, missing permission or expired link.** Cancel and start a new review with the right choices. A cancelled or expired review returns native exit code 2. The Go development launcher may print `exit status 2`.
- **Plan changed.** The runner reads the file again and compares its instructions with the reviewed fingerprint. A change to a step or expected result needs a new decision.
- **Already approved.** The review link closes before execution. Use **Ctrl+C** in the terminal to interrupt an active run. An interruption cannot undo earlier actions or erase evidence already saved.
- **Other operations.** Use the separate [app guide](app-checks.md) for builds, app startup, sign-in and API requests, or [guided recording](record-replay.md) for recording and replay. Those plans do not open a connection page.

For the approval checks and their limits, see the [local review boundary](../security/security-boundaries.md#private-project-review) and [source guide](../engineering/third-party-sources.md#private-project-review).
