# Tuivory integration and updates

[한국어](../tuivory-sync.md) | **English** · [UI style rules](ui-style.md)

## LORA-76 · Menu bar on narrow terminals · Tuivory Go v0.12.9

Verified the [published Go v0.12.9](https://github.com/leechis7/tuivory/releases/tag/go/v0.12.9) tag and Go module origin commit `10ecae4587df2295f6ada6592a37693f40403160`, with checksum `h1:2m+AXV8OjexllNR80tfMrRQGX6adJrukCGLeoMFA5wc=`. This uses the published menu layout from [TVR-39](https://leechis7.atlassian.net/browse/TVR-39).

The menu bar reduces spacing as the terminal narrows. Items that still do not fit are available with their full labels under the rightmost `>`. Click it or press `>` after opening the top menu with F10. LazyOra routes Tuivory's `@overflow` request through its existing menu-opening and focus restoration flow, and uses the public `PopupAnchor` and `MenuPlacement` APIs.

Ran the Linux ARM64 build in tmux through 120→60→40→120 columns in English and 120→70→40→120 in Korean. Spacing tightened, Help opened from `>`, and all items and default spacing returned after widening. Simulated screen tests also covered 20 columns, mouse clicks, and focus restoration after closing the popup.

## LORA-76 · Menu readability · Tuivory Go v0.12.8

Verified the [published Go v0.12.8](https://github.com/leechis7/tuivory/releases/tag/go/v0.12.8) tag and Go module origin commit `48ca7415252286b90bc513a8364d93226b2df046`, with checksum `h1:wxzHKnO80QdY5WjtJDuPMxOp14CwFU1mG/D0ELvmqzk=`. This integrates the changes tracked in the [TVR-7 follow-up request](https://leechis7.atlassian.net/browse/TVR-7?focusedCommentId=11241).

The menu bar and top-level, nested, context, and source editor popups use the public `MenuPalette`. Popups select `MenuBorderDouble`, with `+`, `-`, and `|` in ASCII mode. Tuivory joins Korean labels and mnemonics as in `파일(F)` and underlines matching mnemonic letters in English labels. Menu placement and hit areas use the existing public `BarLayout` and `MenuPlacement` APIs.

Verified four menu types in Korean and English across dark, light, and monochrome themes and 8-, 16-, 256-, and true-color profiles. All 192 simulated frames showed double-line popup borders, and menu bars and popup frames matched across 96 pairs before and after theme round trips. Color appearance on a physical terminal remains to be checked.

## LORA-77 · Tuivory Go v0.12.6

Uses published [Go v0.12.6](https://github.com/leechis7/tuivory/releases/tag/go/v0.12.6), commit `e2ab5ae123fe527654a0693c05079f04398e6126`, module checksum `h1:aRX6SKDdEltUmzMo8UXHZdiZT1VAsH5H0jAQd8S6FrM=`. LazyOra keeps object details and result tabs on one row regardless of window height. [TVR-37](https://leechis7.atlassian.net/browse/TVR-37) makes one row the default in the guide and demos and provides the three-row frame as an option.

Shared form popups use `ShadowOptions.HideTopCap` to leave the first cell at the top right clear. The shared renderer in [TVR-35](https://leechis7.atlassian.net/browse/TVR-35) keeps the bottom corner connected on bright backdrops. The existing object detail `SplitView` routes keys and paste to the pane that holds focus. Integrating `ContainerView.SetFrontInput` from [TVR-36](https://leechis7.atlassian.net/browse/TVR-36) requires replacing `Pages` and is deferred for this update. Existing page input guards and Oracle workflow focus behavior remain in place.

## LORA-77 · Tuivory Go v0.12.5 and shared input request

Uses published [Go v0.12.5](https://github.com/leechis7/tuivory/releases/tag/go/v0.12.5), commit `c4212e335adb68ab06095386c94eedcb8141ac0d`, checksum `h1:IXg5357iMtY/qp3ojzQXJUnJzqGnNT1734Gaoe9WJmY=`. The updated borders and active colors cover SQL, result-area and object-detail tabs. Shadow code is unchanged from v0.12.4, so the two corner changes remain pending.

[Tuivory TVR-36](https://leechis7.atlassian.net/browse/TVR-36) tracks overlay mouse, keyboard and paste isolation, drag cancellation on layer changes, and keeping keyboard focus independent of split-pane hover. The local shared-input experiment was removed. LazyOra still chooses when object details replace the main screen and opens an editor context menu only inside its editor. Integration and verification of shared input isolation await a published Tuivory API.

## LORA-77 · Tuivory Go v0.12.4

Object details hide the underlying SQL screen to prevent the covered editor from capturing mouse presses. Tab clicks still use Tuivory’s own handler.

The character display note in Settings wraps within a bordered area with horizontal padding. Tuivory ShadowAuto draws the lower-right corner as an upper half-block (▀), with shade calculated per backdrop cell. The follow-up related to TVR-29 should check that the bottom shadow remains visually continuous at this corner on bright backdrops in 8- and 16-color terminals.

The connection dialog uses adjacent panels and sizes their height to the fields and buttons. Published ShadowAuto paints a lower half-block (▄) in the first right-hand cell with OffsetY=1. It has no option to omit only that cell while retaining the half-row bottom shadow, so the existing shadow remains. Suggested Tuivory follow-up (related to TVR-29): offer a shared Go/Rust contract that preserves the backdrop in the first right-hand cell while retaining the rest of the right edge and the lower half-row.

The menu bar retains Tuivory’s navigation position but restores its normal colors when the popup closes.

The result grid uses the published `grid.header` token to distinguish the header from the body in 8-color, 16-color, 256-color and truecolor profiles. The active column is bold on the same background.

This audit retains published [Tuivory Go v0.12.4](https://github.com/leechis7/tuivory/releases/tag/go/v0.12.4) at commit `dd8dc51862c8a139d051cd8eddf412e041b593d9`. The app chooses the existing SplitView second slot for object details in compact mode and adjusts row allocation for Messages and DBMS_OUTPUT. [Bilingual verification record](../audits/lora-77-ui-regression.md)

## LORA-74 · Tuivory Go v0.12.4

The result area uses `TabView` and `TabState` from the public `go/v0.12.4` tag (commit `dd8dc51862c8a139d051cd8eddf412e041b593d9`). Tuivory handles tab rendering and input. LazyOra owns Oracle results, execution messages, and output scope. Existing editor compatibility dependencies remain.
The Oracle Free PTY check covered focus after F9/F5, the three tabs, and enabling, copying, and clearing DBMS_OUTPUT. Fullscreen regression checks passed on linux, ansi, xterm, and xterm-256color. The full terminal scenario also timed out at the schema column `CHANGED_AT` on the unmodified v0.18.0 baseline.

## LORA-84 · Tuivory Go v0.12.4

Verified the public Go tag `go/v0.12.4`, commit `dd8dc51862c8a139d051cd8eddf412e041b593d9`, and module checksum `h1:kqpqHrX7r3NrZBdq8KUJUzKIBk4eFOP5+vR9Mlq7OTs=`. [Public release](https://github.com/leechis7/tuivory/releases/tag/go/v0.12.4)

The results grid replaces `SetRowEdited` with `SetRowDraft`. LazyOra supplies verified ROWIDs and draft IDs and owns Oracle verification, saves, and transactions. Tuivory renders the addition, modification, and deletion markers and dims pending deletions. Schema data tab editing remains separate.

## LORA-76 · Tuivory Go v0.12.3

LazyOra v0.14.0 uses the public Go module v0.12.3. The Go proxy resolves tag `go/v0.12.3` to commit `fe6ce139039dc4e9df18de233fbd8f3ec64d537e` with checksum `h1:k7qOV0WvWVg6hd2g0FYQpIB/CqvEuMuXriSQSsb4/Yw=`. [Public release](https://github.com/leechis7/tuivory/releases/tag/go/v0.12.3)

The existing schema details `SplitView` uses the updated module. In v0.15.0, [LORA-87](https://leechis7.atlassian.net/browse/LORA-87) uses public SplitControl and SplitGlyph to connect divider clicks and Alt+F7 / Alt+F9 to collapse and restore the main schema and results panes.

## LORA-50 · Tuivory Go v0.12.2

The public Go module is pinned to v0.12.2. The Go proxy resolves tag `go/v0.12.2` to commit `88265e85d3fba40e36f30249f68e8a56056420a1` with checksum `h1:kLSARzIGaN4QPlC6HbEGy0aTk2up1N7eUOO3lyMjeQI=`. [Public release](https://github.com/leechis7/tuivory/releases/tag/go/v0.12.2)

The result grid uses Tuivory's published `grid.active` and `grid.range` color tokens for the current cell and selected range. The current cell retains its edited background if modified, and its focus highlight softens when the grid loses focus. Tuivory supplies the same color for the current cell and range in the 8-color black-and-white profile. Adoption of candidate colors for other UI roles is deferred.

## LORA-50 · Tuivory Go v0.12.1

The published Go v0.12.1 module resolves to commit `e9fa7b5ebae395acb66549b87326d788a3e2aa82` with checksum `h1:ly1VZP5e5SsrWs0l7tnToC0irWAJpvu+6S0zaEqxTpw=`. It includes the v0.12.0 fix for centering each popup button row. The original reproduction now centers the confirmation buttons at 120 columns and each of the three wrapped exit button rows at 40 columns. LazyOra uses the dedicated grid header background across labels, dividers and trailing space and distinguishes the active column label in bold. [Public release](https://github.com/leechis7/tuivory/releases/tag/go/v0.12.1)

## Shared popup button alignment

Standalone public Go v0.11.1 Modal reproduces left-aligned buttons. At 120 columns the Korean confirmation buttons occupy x=42..58, and at 40 columns a wrapped singleton row hugs the left edge. TVR-7 tracks a shared alignment contract for forms and confirmation, exit and reconnect dialogs. [TVR-7 reproduction](https://leechis7.atlassian.net/browse/TVR-7?focusedCommentId=11109)

## v0.12.3 release preparation

v0.12.3 pins public Tuivory Go v0.11.1 and integrates shared cell editing, real cursors and independent dirty cues. [Release notes](releases/v0.12.3.md). Dated uncommitted/unpublished notes below preserve their validation-time status. User-approved deployment separates implementation/docs commits and verifies remote CI/tag publication. Broader LORA-76 work and the SQL-editor replacement remain.

## LORA-76: Tuivory v0.11.1 shared in-cell editor migration (2026-11-06, unreleased)

Consume published `github.com/leechis7/tuivory/go v0.11.1`, tag `go/v0.11.1`, Origin `aacaa369a830ad22fe5d5bed7a1e4c25830771c5`, checksum `h1:g7Rp4Rlo039vVdrfJ1Xl3s7/C4HK4jB6HXrOyN9y5to=`. The v0.11.0 cursor gate is resolved: integrate public `Grid.BeginEdit`/`Input`/`EditInput`/`EditSession`/`ResolveEdit` and `NewGridView`. Remove the local `inlineCellEditor.Draw`/`MouseHandler`, InputField/full-screen input page and per-cell placement/clipping. The remaining adapter holds Oracle snapshot/column/physical-row identity and its connection to the public session.

Connect public `PreserveCursorTty` to the existing TTY screen factory and remove the consumer DECSCUSR filter. Preserve terminal cursor-shape/blink preferences while retaining the independent unset-TERM ANSI fallback and Win32 key-release compatibility rule. Keep existing Windows native-console selection; physical Windows/macOS consoles, SecureCRT and CentOS blinking were not tested. The [standalone reproducer](../audits/evidence/lora-76-tuivory0111-cursor.go.txt) and [output](../audits/evidence/lora-76-tuivory0111-cursor.txt) show a real cursor `(9,1,true)` without an inserted literal `|`.

Supply Oracle eligibility and initial values through `Prepare`. Enter submission stays pending until the host change-review dialog approves; only then resolve the SDK request and enqueue UPDATE. Rejecting review resumes the same SDK draft without changing source data. Result replacement/tab switching cancels the session and stale approvals enqueue no SQL. Retain Alt+D, Ctrl+U clear, Alt+Delete NULL, original-value copying and independent dirty-cell/gutter cues. Do not expose demo global bindings, Tab edit traversal, range paste, pinning or find as new product commands.

The SDK owns cursor, buffer, glyph widths, pointer handling, styles and rendering; no forced cursor escapes or duplicate editor renderer. Distinguish API availability from consumer integration. The SQL editor's `third_party/tview` replacement and broader LORA-76 work remain. No commit/publication/release.

Validation passed: full tests (UI25.650s), focused race (68.936s) plus final approval/focus-guard race (1.704s), vet, ARM64 build, 96 real-cursor and24 marker combinations, and4 PTY environments. See the [bilingual evidence report](../audits/lora-76-tuivory0111.md), including live-DB/physical-terminal limitations. User review pending; no commit/publication/release.

## LORA-76: Tuivory v0.11.0 integration and editor migration decision (2026-11-06, unreleased)

Consume published `github.com/leechis7/tuivory/go v0.11.0`, tag `go/v0.11.0`, Origin `ebe38b07fceb357b3537a355ba45fffde8832ad1`, checksum `h1:U85LlO5WQzQDcRSfvfiaiXo4ufYXk1WeuquABSvUDWw=`. Restore the dirty-row gutter `*` through public `SetRowEdited` independently from cell `Edited` colors. The SDK renders styles/markers; no row-wide color workaround. Earlier omitted-row-marker notes describe historical versions.

**Defer full editor replacement.** v0.11.0 provides host-approved `BeginEdit`/`EditInput`/`ResolveEdit`, but public `NewGridView` renders a static literal `|` caret. A standalone reproduction reports `GetCursor()=(-1,-1,false)`, without a real visible terminal cursor. [Reproducer](../audits/evidence/lora-76-tuivory0110-cursor.go.txt) · [output](../audits/evidence/lora-76-tuivory0110-cursor.txt). Retain the working InputField adapter and request backend cursor position/visibility across focus/clipping, NULL, pending approval and closure in [TVR-7](https://leechis7.atlassian.net/browse/TVR-7?focusedCommentId=11002). Do not add forced cursor-shape escapes or another consumer cursor workaround. The November 5 missing-API note describes v0.10.2; the current gate is cursor compatibility, not absent editing APIs.

Column pinning/hiding/reordering, range paste, find, view state and Tab edit traversal are available in the SDK but are not connected to product commands in this integration. Retain Oracle approval/ROWID/transactions, original-value copying and global bindings. No approved commit/publication/release; preserve the user's `test/oracle/run.sh` executable mode.

Validation passed: `go test ./...` (UI 22.429s), focused editor/marker `-race` (13.624s), `go vet ./...` and Linux ARM64 `make build`. New consumer tests cover independent cell/gutter markers, focus changes and clearing across 24 dark/light/blackwhite ×8/16/256/truecolor ×Unicode/ASCII combinations. Existing bilingual Enter/double-click real-cursor checks also pass. No live DB, CentOS, physical-terminal, other-OS local build or GitHub CI run in this integration. Await user review; no commit/publication/release.

## LORA-76: shared in-cell editing API request (2026-11-05, dependency pending)

Published Go v0.10.2 (Origin `5e95114869356297c38cf69dc3b1cc46675475eb`) provides an `edit` event through `Grid.Handle("activate")`; `NewGridView` forwards it to the host. It does not yet provide a public control owning input placement, editing lifecycle and submit/cancel. Retain `inlineCellEditor.Draw`/`MouseHandler` and page/focus management until that API is available. Existing Enter/double-click editing remains available; this is not a completed migration.

With user approval, the [TVR-7 request](https://leechis7.atlassian.net/browse/TVR-7?focusedCommentId=10993) specifies a language-neutral contract. Tuivory owns anchoring, clipping, resize/scroll, cursor/focus, input routing, start/submit/cancel and configurable NULL interaction. LazyOra binds stable row/column IDs and revisions, eligibility, initial values, NULL/type metadata and styles, while retaining Oracle ROWID/original-column validation, change approval, UPDATE and transactions. Submission must await host acceptance rather than immediately mutating the source; workspace/tab/source changes must invalidate stale edits.

Once released, remove the local UI adapter and verify Enter/double-click/typing, cancel/NULL, rejected approval, source replacement, narrow/resized views, Korean/ASCII and color modes. Retain the separate Alt+D editor. Distinguish released Go/Rust support from plans; do not implement Tuivory itself in this repository. This update records source/API inspection and the request only: no product change, additional runtime tests, commit or release.

The [additional TVR-7 request](https://leechis7.atlassian.net/browse/TVR-7?focusedCommentId=10995) covers edited-cell presentation. Build on existing cell `Edited`/`EditedStyle` support: Tuivory owns theme/color-depth/character-mode backgrounds, foregrounds, supplementary markers and precedence with selection/NULL states. LazyOra supplies stable changed-cell identity, actual pending state, approval/failure and transaction/refresh-driven clearing. Keep aggregated dirty-row markers independent from cell backgrounds so a single changed cell does not color the entire row. Public API improvements are pending; retain existing presentation.

## LORA-76: in-cell activation clarification (unreleased, 2026-11-03)

Enter and double-click in the main SQL result grid share an immediate in-cell edit action. Editable cells use the existing public InputField; the cursor stays inside the selected cell through resizing. Unavailable edits remain in the grid with an explanation instead of opening details. Keep Alt+D dialog, context/View-menu cell details and existing Oracle guards/ROWID projection. F4 remains object description. No shared rendering engine or forced cursor-shape escape was added; cursor appearance/blinking follows the terminal setting for SecureCRT compatibility. User review pending; no commit/publication.

## LORA-76: grid feature audit (2026-11-03, no product fix)

Compared the last custom renderer in v0.11.3 with v0.12.2/shared SDK v0.10.2: 47 observations per version and the same 24 existing tests. Found nine behavior/presentation gaps across navigation, wheel selection/copy targets, header interactions, style attributes and dirty-row indicators. Editable-result inline/dialog editing remains under the tested conditions. See the [bilingual report and evidence](../audits/lora-76-grid-regressions.md) for shared-SDK versus Oracle-adapter ownership and unverified live-DB scope. No source fix, commit or publication.

## v0.12.2 release integration

v0.12.2 pins published Tuivory Go v0.10.2 (Origin `5e95114869356297c38cf69dc3b1cc46675475eb`). First-party app/tests have no direct tview/tcell imports; retain the editor replacement for input/performance compatibility. Adopt the public SQL analyzer, actual-label F10 placement, glyph/contrast fixes and right-one-cell/bottom-half-row shadows. [Release notes](releases/v0.12.2.md). The dated uncommitted/unreleased notes below describe their validation-time state; broader layout/editor scope remains open.

## LORA-76: v0.10.2 Windows facade fix (2026-11-03)

Consume published Go v0.10.2, Origin `5e95114869356297c38cf69dc3b1cc46675475eb`, checksum `h1:iPVsFzd0TLAsADWvMRnP6S0kD0OsZsZzglGAyOeob+Y=`. Platform-aware generation fixes the Windows import failure, without consumer shims or removal of Windows support. Upstream withdrew v0.10.1; earlier dated evidence below is historical. Resume v0.12.2 through PR #70 and Windows/all-platform CI. [Integration evidence](../audits/lora-76-tuivory0102.md).

## LORA-76: Tuivory v0.10.1 half-row shadows (2026-11-03, uncommitted/unreleased)

Consume published Go v0.10.1, tag `go/v0.10.1`, Origin `287ab1d17e3834c13359645d4a4ec132e83ed345`, checksum `h1:Q/cz8UMFjfANg0Xi/jKtSWcuhtA79vBwW1xs3myr78E=`. Existing ShadowView/ShadowAuto renders one cell right and half a row down using Unicode `▀` or ASCII `.`, still reserving a full layout row. No duplicate renderer. See the [bilingual integration/verification report](../audits/lora-76-tuivory0101.md).

## LORA-76: Tuivory v0.10.0 regression improvements (2026-11-02, uncommitted/unreleased)

Consume published Go v0.10.0, tag `go/v0.10.0`, Origin `1697765b366facfc82120ef4f6c9a18a73437524`, checksum `h1:MZKtI82SYZpVhFTj3zRNJc5x3wtoWEn06Lbj9CNGcp8=`. Existing public APIs deliver glyph preservation, splitter/syntax/comparison styles and responsive confirmations without duplicate host layout fixes. All 1,272 screen combinations pass, resolving 24 previous failures. See the [bilingual integration/revalidation report](../audits/lora-76-tuivory0100.md). The v0.9.0 audit below is historical pre-fix evidence.

## LORA-76: comprehensive runtime UI audit (2026-11-02)

Audited 1,272 real-application drawing combinations. Korean glyph loss, invisible light/8 splitters and offscreen reconnect buttons remain; this work is not release-ready. Independent SDK reproductions and host causes are tracked separately in existing LORA-76/TVR-7. See the [bilingual audit report](../audits/lora-76-ui-runtime-audit.md) for coverage, defects and unverified environments. No additional product fixes, commits or publication were performed.

## LORA-76: Tuivory v0.9.0 SQL analyzer adoption (2026-11-01, uncommitted/unreleased)

Verified public `github.com/leechis7/tuivory/go v0.9.0`, tag `go/v0.9.0`, Origin `3aadb547a40f8be58b55268300dc613b6f1b8db1`, Sum `h1:fY/1eZcDws90Z9Vb60JQ4GruNNBuX9Y9dU450o3Bkz8=`. Continue on the existing v0.8.0 branch and replace the host highlighting lexer/classification vocabulary with the public SQL analyzer. A minimal display adapter maps original byte ranges/common roles to the retained editor callback; analysis errors render plain text instead of stale colors. Preserve 268 offline completion candidates as separate application data. Execution/safety decisions do not consume highlighting results.

First-party application/test direct tview/tcell imports remain zero. Retiring the editor replacement is a separate task: shared-editor Tab/Ctrl+Left behavior and large-document layout costs differ from the current contract. Analysis and byte-editing APIs are available; defer full editor replacement on actual compatibility/performance evidence, reported to TVR-24, rather than building a duplicate editor locally. See [v0.9.0 evidence](../audits/lora-76-tuivory090.md). Released v0.12.1 still contains Tuivory v0.5.0.

Top F10 popups use actual public Menu.BarLayout() label coordinates and MenuPlacement() clamping instead of the host’s equally spaced screen-width calculation. Verify bilingual labels, narrow widths, resizing and nonzero parent origins.

## LORA-76: Tuivory v0.8.0 single-import proposal (2026-11-01, uncommitted/unreleased)

- Verified public `github.com/leechis7/tuivory/go v0.8.0`, tag `go/v0.8.0`, Origin `46cc506d0e9234cdd1c7f1b0a2033269e39476c7`, Sum `h1:z9afgCzv5OShNQLFH92dEm5pROEGB5SnenONPGLZuMo=`. No copied SDK source or local Tuivory replacement.
- Migrate first-party application/test tview and tcell imports to the published root facade. Use SDK `WidgetForm`, `WidgetTextView` and other compatibility names where semantic models conflict; do not introduce a consumer shim. Read live global borders through `GetBorders()`.
- Public `SurfaceView` owns opaque borderless popup cards, replacing the Flex/Box workaround while retaining themes, ASCII, modal blocking, shadows and selection.
- **Zero direct imports does not mean removal of the editor fork.** v0.8.0 `TextArea` aliases the backend and lacks the existing `SetTextStyleFunc` callback. Semantic `TextDocument.SetByteSyntax` exists but does not preserve the complete current byte-selection/Replace, undo/redo and large-document display contract unchanged. Retain `third_party/tview` replacement to preserve syntax colors, original text and keymaps; do not claim the fork is retired.
- Released LazyOra v0.12.1 still contains Tuivory v0.5.0. See [proposal and validation](../audits/lora-76-tuivory080.md) for application, commit, publication, CI and release status. Dated entries below are historical.

## v0.12.1 release adoption

v0.12.1 includes published Tuivory Go v0.5.0, releasing the popup/source-menu/deprecation integration below with bilingual docs and actual PTY captures. Full zero-direct-tview-import migration remains dependent on TVR-22–26's language-neutral APIs. Unreleased/uncommitted labels below preserve validation-time history; earlier v0.12.0 still contains v0.4.0.


## LORA-76: Tuivory-first v0.5.0 adoption (2026-10-31, unreleased)

Development dependency: `github.com/leechis7/tuivory/go v0.5.0`, tag go/v0.5.0, Origin `26da505af4b818bb8c3c272e5970c411d9bde92b`, Sum `h1:KjY4+GAHeY6SULi6++Gv3TaUUS/jTZ2UEpgDsRGmKxo=`. Replace popup drawing with public ShadowView/DimRegion, migrate source-edit actions to the common menu and retire deprecated consumers. Preserve form geometry with explicit Auto right-one/down-one offsets and preserve underlying colors with Dim.

This does not remove every tview control. Separate available Tab/List/Panel/Split/Status integration from missing APIs. User-authorized requests TVR-22 (borderless surface), TVR-23 (secret input/buttons/forms) and TVR-24 (Editor/TextView) are in the separate Tuivory backlog. See the [inventory, requests and evidence](../audits/lora-76-tuivory050.md). Released v0.12.0 still ships v0.4.0; these changes are not committed, published or released.


## v0.12.0 release adoption

v0.12.0 pins Tuivory Go v0.4.0 and includes the menu/grid/surface/disabled improvements below. User-approved publication separates implementation/docs/release preparation through dev/main PRs, CI and a formal tag. Unreleased labels and evidence below preserve their implementation/review times; the current dependency is v0.4.0. Remaining application panel/split/footer work in LORA-76 is outside this release.


## LORA-76: Tuivory v0.4.0 borders, surfaces and disabled states (2026-10-30, unreleased)

Verified public `github.com/leechis7/tuivory/go v0.4.0`, [go/v0.4.0](https://github.com/leechis7/tuivory/releases/tag/go/v0.4.0), Origin `fef7a7b2247d1c68ef0fb1469e6a2fc2e1cec9b5`, Sum `h1:rhyWAiaCladiGiRSs/K97VpCyDj4FCma539665KazeU=`. Upgrade the current uncommitted menu/grid branch from v0.3.0; no source copy/modification/local replacement.

- Place the original MenuView directly in public PanelView for single borders, title clipping, surface fill and wide-glyph protection. Remove the separate manually drawn Box and extra menu WideSafeScreen wrapper. The app retains placement/size/title/zero padding and command/focus binding. Ordinary focused panels retain double borders.
- Public TextOnSurface binds ordinary body/hint/info/warning text to the actual surface and corrects poor contrast without replacing explicit input/selection/edited backgrounds. GridView's public PreserveBackgrounds default preserves result styles.
- Consume public DisabledStyle and common gray/Dim presentation, removal of ordinary disabled prefixes and exclusion from focus/click/activation. Keep 4.5:1 reference checks for ordinary text; use the new shared 2:1 disabled target plus a distinct cue only for inactive controls. Actual eight-color Dim brightness depends on the terminal.
- Upstream's resize deadlock fix is in its private playground reflow queue. LazyOra does not copy that application code: keep host terminal lifecycle and separately exercise actual PTY resizing and continued interaction.

The v0.3.0 entry below records the preceding local stage. See the [current bilingual v0.4.0 evidence](../audits/lora-76-tuivory040.md). Released v0.11.3 still includes v0.2.0; no commit/publication/release yet. Remaining LORA-76 panel/split/footer work is not complete.


## LORA-76: Tuivory v0.3.0 menus and result grid (2026-10-29, unreleased)

- Published module: `github.com/leechis7/tuivory/go v0.3.0`, [go/v0.3.0](https://github.com/leechis7/tuivory/releases/tag/go/v0.3.0), Origin `dabab8b8d9b23e9c641231b5358301e3fbb45431`, Sum `h1:yvisKQpR9gB90Hge+K0b8NvJJI38LT6gMnH2YE3VTkQ=`. Import the public module without copying/modifying Tuivory or using a local replacement. Retain the existing tview replacement for SQL editing extensions.
- Menus: public `Menu`, `MenuView` and `MenuBarView` own rendering, separators, disabled items, nesting/back, scrolling and pointer navigation. Remove the former List renderer and local list navigation. The app owns command grouping/eligibility, F10/Shift+F10/Alt entry, existing Left/Right top-level navigation policy, original-panel restoration and single-border card placement. Protect the entire card with the existing `WideSafeScreen` wrapper.
- Grid: configure the same public `Grid` with the `data` preset/options for row numbers, separators, stripes, numeric alignment, current cell/row, ranges, edited cells and status; render through `GridView`. Remove the local result-body renderer and gutter/divider overpainting. `GridSource` provides original values by visible window; `GridCellInfo` supplies display/NULL/numeric/edit metadata. The legacy Table retains application metadata/selection compatibility and never paints the result body. Inline-editor coordinates use public `Geometry`.
- Preserve Oracle ROWID/original mappings, sorting/filtering/paging, transactions, edit confirmation, partial-LOB copy guards, TSV/OSC52 and global keys in LazyOra. Do not install the library demo's F5–F12 bindings. Disable header-click sorting; retain existing sort commands.
- Visual changes: the current row number uses `>`; common width clipping uses `~`. Edited-cell backgrounds and status `*` remain, but row-number `*` is omitted. A common row Edited state would color every cell, so supply only cell-level Edited metadata. Feed localized product status through common StatusLine.
- TVR-17 grid options are now published and consumed. This does not complete panels/splitters/footer or LORA-73–75 application workspaces. See the [bilingual verification record](../audits/lora-76-menu-grid.md). Released v0.11.3 still contains Tuivory v0.2.0; these source changes are not committed, published or released yet.


## LORA-76: component/application boundary correction (2026-10-29, review)

Tuivory is a TUI component library. Prefer public APIs for reusable control rendering, internal focus/selection/input, style/options and glyph-overlap protection. LazyOra owns actual connection/settings/help screen composition, application layout/sizing/order, cross-component focus, global shortcuts and data/action binding. Host UI composition is normal, not an unfinished migration. Withdraw the earlier proposal to transfer all host screen UI; see the [corrected ownership table and sources](../audits/lora-76-tuivory.md).

Corrected the TVR-7 description and overly broad request comment in Korean/English. Keep [TVR-17](https://leechis7.atlassian.net/browse/TVR-17), its single simple grid with options/presets and both comparison images. Avoid duplicated shared controls without delegating whole application screens. This changes review records, not application code or published assets.

## LORA-76: omit duplicate column-leaf icons (2026-10-29, v0.11.3)

Retain public Tuivory Go v0.2.0 / go/v0.2.0 / 987d1a6786033a6bf063235b5e7fea7b565f0af0. TreeView already supplies a leaf marker (Unicode · / ASCII .); leave public TreeNode.Icon/ASCIIIcon empty instead of adding LazyOra's · / C column icon. Recover two cells per column while preserving the default marker, indentation, identity, selection and details actions. Do not copy or change the renderer. Any future option to hide the built-in marker belongs to Tuivory before consumption. This display improvement ships in v0.11.3; existing v0.11.2 assets remain unchanged.

## LORA-76: shared UI via Tuivory v0.2.0 (2026-10-29, v0.11.2)

- Source: [public go/v0.2.0 release](https://github.com/leechis7/tuivory/releases/tag/go/v0.2.0), commit `987d1a6786033a6bf063235b5e7fea7b565f0af0`. Verified module Origin and Sum `h1:q+NJW7/inCfX1cbGLIlEihF8mo/i86cGHozvl9VL6Gw=`. Go 1.24, tcell/tview and AGPL-3.0-only requirements are compatible. No local module replacement or upstream source copying.
- Adopted: draw the whole shared popup (backdrop/card/shadow/child borders) through public `WideSafeScreen`. Remove local `popupFill`; use `CellText` for clipped labels, with its common `~` omission marker. Retain LORA-79 physical-output regressions.
- Host adapter: the new drawing API uses `Put`; route Put/SetCell/PutStr methods through the existing display-only ASCII conversion. Preserve originals, cell widths, copying and preferences without reimplementing wide-glyph repairs.
- Reviewed: existing style/widget/tree APIs remain. Style values are unchanged; Choice now uses common overlap repair. Do not bulk-replace application state with new Form/FocusStack/Menu/Grid/Tab/Panel/Split/Status models. See [adoption/defer review](../audits/lora-76-tuivory.md) for behavior differences and follow-up issues.
- Policy: solve shared UI defects through public Tuivory APIs; arrange missing capabilities in the separate Tuivory project before consumption. Keep product Oracle/command/data adapters distinct. This ships in v0.11.2; existing v0.11.1 binaries remain unchanged.

## LORA-79: wide-glyph modal boundaries (2026-10-28, v0.11.1)

Retain the public `github.com/leechis7/tuivory/go v0.1.0` dependency, tag `go/v0.1.0`, source `c034a00b1db92ee7ad4abd1ea5956907f1c1a124`; rechecked Go module Origin. The open Tuivory Choice already protects wide-glyph boundaries. This defect is in LazyOra's own popup card/shadow composition. Continue importing the public package without upstream edits, source copying or a local replacement.

`popupFill` in `form_popup.go` clears both cells of a background glyph cut by either edge of a card/shadow row, preserving intact outside glyphs/styles. Previous checks inspected logical cells and single-cell backgrounds, missing skipped physical output. New regression tests compare the actual buffer after `Show()`, covering Korean/English, three dialogs, 12 theme/color combinations, resizing, Korean/CJK/emoji/combining marks, background restoration and preserved SQL/results/focus. See the [bilingual verification record](../audits/lora-79-popup.md). This fix ships in LazyOra v0.11.1; existing v0.11.0 assets are unchanged. A general public popup/overlay boundary-protection API belongs to the separate Tuivory project and can be adopted in a later LazyOra issue once available.

## LORA-78: capability detection and ASCII display (2026-10-28, v0.11.0)

Keep public module v0.1.0, tag go/v0.1.0, commit c034a00b1db92ee7ad4abd1ea5956907f1c1a124. Connect TreeView.ASCII to the effective mode. LazyOra displayLayout/asciiScreen substitutes compatible glyphs only while drawing existing tview screens. Data, language preferences and terminal I/O protocols remain application-owned; do not copy or develop upstream sources here. Wire the unused Tuivory Panel/Split ASCII options when those components are adopted in their own issues.

CharacterSet and CanDisplay provide estimates, not real font coverage. [Terminal guidance](terminal.md) describes saved/manual modes, CLI precedence and original-data preservation. Full race/vet/ARM64 build, 144 simulated screen combinations and three local PTY runs passed. See the [bilingual validation record](../audits/lora-78-ascii.md) and Jira review comment for original-data preservation and real remote-font/live-DB limits.


## Current state

**Released LazyOra v0.11.3 ships Tuivory v0.2.0**, module `github.com/leechis7/tuivory/go`, release tag `go/v0.2.0`, source commit `987d1a6786033a6bf063235b5e7fea7b565f0af0`. It uses the single public `tuivory` package. TUIS is no longer a dependency; earlier TUIS entries in the Korean record document the migration history.

The Go module lives under the upstream repository's `go/` directory. Current development sources specify `@v0.5.0` (released LazyOra v0.10.2 used `@v0.0.1`); the repository tag includes the `go/` prefix. Do not import upstream `internal` packages or replace the module with a local checkout.

| LazyOra area | Tuivory responsibility |
| --- | --- |
| `style_tokens.go`, `theme.go`, `widgets.go` | Themes/profiles, surfaces, forms, lists, checkboxes, editor and borders |
| `choice.go` | Public Choice component, Form attribute isolation and wide-glyph overlay handling |
| `grid.go`, `grid_inline.go` | Grid palettes, header/current/NULL/edited/range styles and decoration colors |
| `sql_colors.go` | Style for tokens classified by the application lexer |
| Comparison, tabs, toolbar, popup, splitter | Corresponding component/state styles |

The old lowercase `themeColors`/`gridColors` fields are value adapters, not independent palettes. The app retains Oracle execution/transactions, SQL lexer, Toad keymaps, data identities, clipboard/export values, widget lifecycle, focus and popup input blocking. Theme reapplication preserves existing widgets and hidden-tab state instead of rebuilding them.

Both sides use compatible Go/tcell/tview requirements. The main module's tview replacement applies to dependencies too, preserving LazyOra's SQL-highlighting TextArea extension. Tuivory uses AGPL-3.0-only, as does LazyOra; retain dependency notices.

## Update procedure

1. Check the published upstream release, exact source commit, public API and dependency/license changes.
2. Record differences in the related LORA issue. Develop Tuivory itself in its separate project.
3. Update with `go get github.com/leechis7/tuivory/go@<version>`, then `go mod tidy`.
4. Adjust application adapters rather than copying shared style implementation or changing Oracle behavior incidentally.
5. Check all 12 theme/profile combinations, focus/selection/input/popup states and theme round trips. Check SQL/password values, scroll, pending-edit markers and copying. Run appropriate regression/race/vet and default Linux ARM64 build checks.
6. Record the version, affected areas, evidence and remaining real-terminal checks in both language guides. Commit/publish/release only within the user's authorization.

## LORA-72: public v0.1.0 tree (2026-10-28, v0.11.0)

LazyOra v0.11.0 pins `github.com/leechis7/tuivory/go v0.1.0`, tag [go/v0.1.0](https://github.com/leechis7/tuivory/releases/tag/go/v0.1.0), source `c034a00b1db92ee7ad4abd1ea5956907f1c1a124`. Module Origin and checksums were verified; no source copying or local replacement is used. LazyOra v0.10.2 contained v0.0.1.

`browser_tree.go` delegates rendering/navigation/scroll to public Tree/TreeState/TreeView while preserving Oracle identities and asynchronous job references. `browser_columns.go` fetches table/view columns on expansion and caches them within the current list. Filtering/type changes retain cached branches; refresh, owner changes and reconnects replace them. Late responses require the original node instance to remain in the current cache. Preserve selectors, filtering, click/Enter details and focused double borders.

Adapt the public NewStyles semantic values to tree palette roles rather than mixing in the separate draft candidate palette. Defer Tab/Panel/Split/Breadcrumb/Status adoption to LORA-73–76; this task does not complete those issues.

Validation passed: existing UI regression, six tree-specific tests (including 12 theme/color combinations), 5,000-object navigation, full `go test -race ./...`, `go vet ./...`, and Linux ARM64 `make build`. Checked 93 local documentation links and eight sections in each embedded guide before adding this audit link. No fresh remote-terminal or live-database connection test, remote CI, publishing or release was performed. See the [bilingual validation record](../audits/lora-72-tree.md).

## Evidence and migration history

The public v0.0.1 implementation was compared with the previous TUIS styles/widgets. Nine corresponding runtime files match after package/import/comment-name normalization; structure and the public entry point changed. The token draft format changed too, but LazyOra does not consume that candidate JSON directly.

Fresh verification after migration passed full race/vet and ARM64 build. The 3,216 simulated frames matched the original dev baseline after normalizing only random test-directory text; 1,608 theme-roundtrip pairs were unchanged. Captured role/SQL style values matched. The reference-palette contrast analysis is not a guarantee for every customized terminal.

See [dated verification (Korean)](../audits/lora-70.md), [machine-readable comparison](../audits/lora-70-tuivory-comparison.json) and [v0.10.2 release](https://github.com/leechis7/lazyora/releases/tag/v0.10.2). TUIS pseudo-version/v0.1.0 checks remain historical evidence, not the current dependency.

Final acceptance is **zero direct tview imports in LazyOra app/tests**. Request the complete control/layout/type/constructor/editor facade in [TVR-26](https://leechis7.atlassian.net/browse/TVR-26) and general containers in [TVR-25](https://leechis7.atlassian.net/browse/TVR-25). SDK-owned compatibility aliases are permitted; a local consumer shim is not completion. Current v0.5.0 alone does not meet the entire target.

Tuivory contracts are language-neutral: Go and Rust today, Python/JavaScript/C/C++ in the roadmap. LazyOra is a Go consumer; TVR-22–26 request shared semantics plus language-specific adapters, not Go-only component design. Released and planned language support remain distinct.
