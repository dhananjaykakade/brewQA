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

## If a check stops

- **Wrong folder, missing permission or expired link.** Cancel and start a new review with the right choices. A cancelled or expired review returns native exit code 2. The Go development launcher may print `exit status 2`.
- **Plan changed.** The runner reads the file again and compares its instructions with the reviewed fingerprint. A change to a step or expected result needs a new decision.
- **Already approved.** The review link closes before execution. Use **Ctrl+C** in the terminal to interrupt an active run. An interruption cannot undo earlier actions or erase evidence already saved.
- **Other operations.** Use the separate [app guide](app-checks.md) for builds, app startup, sign-in and API requests, or [guided recording](record-replay.md) for recording and replay. Those plans do not open a connection page.

For the approval checks and their limits, see the [local review boundary](../security/security-boundaries.md#private-project-review) and [source guide](../engineering/third-party-sources.md#private-project-review).
