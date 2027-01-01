# Ferro TUI implementation plan

The first release targets a single workflow. Open a trusted folder, run a Ferro check, bring the result into a conversation and review the suggested change. A tool-only session should work offline after installation.

## Shipped in 0.1.0

| Area | Implementation | Verification |
| --- | --- | --- |
| Workspace | Three starting views, keyboard and mouse navigation, saved splits, seven palettes | Simulated terminal tests and real terminal captures at two sizes |
| Toolchain | Public action catalog, per-platform pins, checksum verification, compiler diagnostics | Archive tests, real compiler check and local tool discovery |
| AI | Installed agent picker, streaming adapters, explicit attachments, three editing policies | Subprocess fixtures, patch validation and an end-to-end simulated conversation |
| Generated UI | Typed layout proposals with a preview and public action references | Unknown properties, excessive layouts and private actions fail closed |
| Extensions | User-owned manifests and pinned GitHub registry artifacts | Digest, permission, input validation and cancellation tests |

The [component roadmap](COMPONENTS.md) tracks subsequent workspace, review and multi-agent features through 0.11.0. The [Mod catalog](MODS.md) now supports live forms, menu placement and provider bindings.

## Architecture

The [Ferro core](../src/) builds a versioned manifest of public actions, permissions, starting views and terminal colors. It consumes [Ferro Theme v0.2.0](https://github.com/Helms-AI/ferro-theme/tree/v0.2.0). The generated JSON is checked in so users can build the terminal host with Go alone. CI rebuilds and compares the manifest.

For live colors, the host embeds the published [Ferro Theme v0.5.0](https://github.com/Helms-AI/ferro-theme/releases/tag/v0.5.0) `theme.wasm` and checks its SHA-256 digest before compilation. Both built-in and installed themes use `resolve_theme_snapshot_json`. The host sends original package bytes to a fresh instance and reads resolved terminal tokens. To update the engine, verify the release assets against `SHA256SUMS.txt`, update the embedded file and digest in `theme_runtime.go`, and run `make check`. The Midnight test fixture matches the release and the [public catalog](https://ferro-theme-catalog.killacoda.workers.dev/v1/catalog.json).

The [Go terminal host](../hosts/terminal/) owns the event loop, responsive layout tree, rendering, preferences and OS subprocesses. The UI reads typed updates on one event loop. Process adapters accept argument arrays and support cancellation. The assistant proposes an operation which the host validates against the action catalog, layout grammar or patch rules. Private executables have a separate storage and permission path.

## Build from source

Go 1.24 or newer is required. Run `make build` for `target/ferro-tui`. Run `make test` for Go vet and the race-enabled suite. Run `make install` to provision the public tools and install to `~/.local/bin`. Set `BIN_DIR` to choose another destination.

For development of the core, install Ferro 0.3.0, ferro-architect 0.5.0 and Clang. Place Ferro Theme v0.2.0 alongside this checkout, using a clean dedicated checkout if needed.

```sh
git clone --depth 1 --branch v0.2.0 https://github.com/Helms-AI/ferro-theme.git ../ferro-theme
make check
```

Set `FERRO_BIN` and `ARCHITECT` to absolute executable paths when the tools are outside PATH. Run `make generate` after modifying the public contract. The full check tests both languages and verifies the generated manifest and atomic component audit.

The initial import seeds `main` and `develop` at the same revision. Future work goes through feature branches into `develop` and a reviewed release branch into `main`. Keep VERSION, CHANGELOG, the installer and the Ferro version function aligned. Run `make release`, verify the host archives and attach the three binaries, SHA256SUMS.txt and install.sh to the matching tag.

## Conversational Mods

| Milestone | Depends on | Acceptance |
| --- | --- | --- |
| [Dashboard discovery](MOD-DASHBOARDS.md) | Versioned dashboard contract | Search examples offline and edit one in Chat before provider review |
| [Contextual revisions](MOD-DASHBOARDS.md#edit-the-dashboard-in-front-of-you) | Saved Mod identity and visible pane bindings | Edit a focused dashboard by verified identity and preserve its pane after approval |
| [Local dashboard templates](MOD-DASHBOARDS.md#start-with-a-local-template) | Dashboard contract and draft history | Preview, review and register a fresh declarative template offline |
| Extend a saved board from a reply table | Reply picker and verified board revision | Add one named searchable table, undo the insertion and review the exact change before saving. |
| Readable dashboard tabs | Terminal cell widths and shortcuts | Redistribute space between titles before collapsing to one active name with arrow navigation. |
| Faster repeated template previews | Immutable embedded catalog | Decode once per process and test isolated edits under concurrent access. Local template files continue to reload. |
| Review an unsaved workflow | Independent draft, current answers and comparison approval | Inspect a one-off brief, compare approved replies and return to editing without registration or changing the layout. |
| Pick a workflow for selected tasks | Task marks, saved workflow search and verified snapshots | Search handoff designs without losing the task filter. Return with Esc or inspect a local preview. |
| Choose a handoff design in Chat | Verified saved workflow and board scope | Substitute a local render-only workflow without copying its defaults, registration or live answers. |
| Review a task handoff | Bundled schema 1 workflow and scoped task snapshot | Ask agents for missing checks or stop conditions after inspecting a rendered handoff. Keep registration and sharing separate. |
| Review a linked workflow | Painted dashboard link, rendered standalone form and approved question | Stage the selected review from a standalone or bound dashboard and reject a changed selection, registration or brief. |
| Verify detached review questions | Saved workflow source snapshots | Recheck the originating workflow for a preset even after excluding its context, including approval and retry. |
| Reuse formatted brief rows | Active draft preview and styled Markdown rows | Scroll without reparsing unchanged text. Check simulated cells after edits, question changes and resizing against fresh previews. |
| Compare workflow questions | Session design history and form preview | Keep question-only revisions available locally. Compare the literal question independently of rendered context, and inspect the diff before saving. |
| Ready-to-review engineering starters | Static questions and workflow command palette | Ship risk prompts with mission and PR starters. Show a palette cue after rendering when comparisons are available. |
| Inspect saved workflows | Filtered library snapshot and verified render-only design | Review fields and an optional agent question before opening. Preserve search on return and recheck the file on Enter. |
| Start a saved review in Chat | Verified workflow question and named agent selection | Stage the saved question with a current rendered brief and all requested recipients or keep the correction local. |
| Edit review questions in Ask | Mod-defined agent reviews and draft history | Add, replace and remove static questions offline. Retain them across provider revisions without including them in design prompts. |
| Mod-defined agent reviews | Render-only form manifest and verified comparison snapshots | Stage a static question separately from the exact rendered brief. Require explicit host approval before dispatch. |
| Prevent ambiguous field edits | Shared workflow field checks | Reject canonical equivalents and labels differing by a zero-width space without rewriting stored labels or loosening exact reuse. |
| Inspect and accept shared steps | Workflow step details and matching fields | Distinguish reused answers from new fields and recheck the source on Ctrl+R. |
| Explicitly reuse shared workflow inputs | Validated step insertion | Share only identical definitions on request, keeping existing answers and rejecting ambiguous or mismatched fields. |
| Check compatibility before appending | Isolated trial revision and picker snapshot | Show incoming field labels without answers or instructions, then recheck the selected source before appending. |
| Find a workflow step in Ask | Shared starter picker and atomic workflow insertion | Search saved and bundled steps in place, preserve the draft and verify source freshness before insertion. |
| Append a workflow step in Ask | Verified workflow sources and reversible edits | Add fields and instructions together while retaining existing answers and the original render action. |
| Compose saved workflows by name | Verified workflow snapshots and composition | Combine two to four local forms by ID or registered name, retaining instructions without copying saved defaults. |
| Inspect starter manifests offline | Shared guide catalog | Return exact bundled previews by stable ID for local tools without reading the installed Mod catalog. |
| Discover dashboard and workflow starters together | Versioned starter guide | Search by name, kind or ID and preview locally or stage an editable Chat request. |
| Combine saved and bundled workflows | Verified render-only snapshots and ordered selection | Retain original text and field order, exclude defaults and live answers, and focus invalid sources for removal. |
| Combine workflow templates | Render-only preview forms and named composition | Build one workflow with ordered fields and original instructions and one-step undo. |
| Recover from tab conflicts | Source-indexed validation and mark review | Focus the conflicting template even when filtered out, then remove it without losing other selections. |
| Review and reorder marked designs | Frozen selection and local activation checks | Reorder marked templates, launcher links and pack contents without losing filter or cursor. |
| Mix starter and saved tabs | Searchable snapshot selection and dashboard tab composition | Mark up to four designs across searches and verify every source before preview. |
| Combine saved dashboards from Chat | Verified local sources and tab composition | Copy independent views with their original titles and no inherited registrations. |
| Compose named dashboards in Chat | Starter resolution and pack tab history | Preview two to four compatible designs in order and undo the whole combination. |
| Name a starter in Chat | Versioned workflow and dashboard starter catalogs | Resolve an exact ID or full title to a named local preview with undo and save review. |
| Discover dashboard starters offline | Bundled templates and metric projection | Publish stable starter IDs and preview prompts for every design and verify each prompt in Chat. |
| Choose a dependency starter in Chat | Exact built-in names and dependency review | Skip the template picker without bypassing preview, compatibility validation or registration review. |
| Keep stale review warnings visible | Dependency registration and catalog refresh | Flag changed references in both summary and JSON. Hide the save shortcut and preserve preview recovery. |
| Revalidate missing dependencies at save | Source identity, compatible projections and reviewed registration | Identify the referring dashboard, preserve the requested ID and block stale saves before writing. |
| Keep Mod save review concise | Structured action summaries and a separate JSON viewer | Wrap save paths by folder. Keep JSON in the builder’s Tab view and retain inline manifest review for the standalone wizard. |
| Create a referenced Mod in Chat | Verified missing targets and named starters | Resolve exact workflow or dashboard IDs and honor shared metric requirements when the same target is also a link. |
| Create missing dependencies | Verified dependency browser and starter templates | Preview a new workflow or dashboard with the exact missing ID. Check source and target again and require save review. |
| Repair a selected dependency | Dependency browser and replacement review | Offer compatible targets for the selected broken link, restore search after cancellation and preview the repair before saving. |
| Follow dashboard dependencies | Direct references and verified file snapshots | Tab inspects a child without activation. Block cycles and changed files, bound traversal to 12 dashboards and restore each search on Esc. |
| Inspect dashboard dependencies | Typed local link resolution and reverse usage | Search workflow, dashboard and shared metric targets, including inactive tabs. Trace callers of missing links and return to the filter. |
| Inspect pack compatibility | Atomic tab composition | Check the full pack from a filtered selection. Explain conflicts or offer a reversible preview without another file read. |
| Compose an entire template pack | Snapshot, tab validation and draft history | Preview the remaining templates in order, undo as one edit and reject conflicts without partial changes. |
| Plan from a task selection | Cross-search marks and reviewed mission editor | Ctrl+L plans from the marked set or current results. Return to the same search and cursor after cancellation. |
| Plan a mission from project tasks | Scoped board snapshots and agent review | Select open, active, pending or completed tasks in Chat. Keep board data separate from instructions and recheck before sending. |
| Review tasks marked across searches | Scoped marks and comparison return state | Temporarily show the marked set, remove rows, retain marks on agent cancellation and restore the prior search and selection. |
| Curate tasks across searches | Scoped board positions and reviewed agent context | Mark nonadjacent tasks for a handoff or a comparison. Revalidate the exact subset and restore marks on cancellation. |
| Restore the active appended tab on redo | Bounded draft history | Restore the selected appended tab, respect a prior switch and rebuild all hit targets on paint. |
| Compose templates from an open pack | Ordered title snapshot and draft history | Search local designs, insert a section or tab, undo the change and keep editing without reopening the file. |
| Inspect a template before preview | Validated design snapshot and local dependency review | Tab shows actions, metrics and missing references. Esc restores the filtered picker and the original in-memory design. |
| Review portable dependencies | Ordered local reference discovery | Show exactly which local IDs are exported, count distinct targets offline without disclosing identities and skip host menus. |
| Export a dashboard collection | Verified library selection and pack v1 | Preserve mark order, reject invalid combinations before path entry and recheck all sources and the destination upon approval. |
| Name a dashboard and choose its starting point | Shared template picker and verified dashboard snapshots | Search bundled and eligible saved views. Reject changed sources and drafts before opening an independent preview. |
| Match link review to the draft | Ordered dashboard traversal | List each available destination once in preview order. Flag the first conflicting shortcut encountered during composition. |
| Build a workspace launcher | Dashboard starters and host navigation | Preview and edit six local shortcuts offline, then inspect all targets before registration. |
| Open layouts from a dashboard | Host navigation and saved layouts | Filter, inspect and switch layouts without consuming an unrelated Chat draft. |
| Propose a named palette from a dashboard | Theme catalog and host preview | Only exact built-in IDs are accepted. Inspect the target at save time and require a separate decision to apply it. |
| Discover available theme IDs | Shared compiled workspace manifest | List public palette IDs and names offline in the same order as the preview picker without exposing settings |
| Clarify dashboard actions | Host link labels | Distinguish the action in a live dashboard from the surface described in a save review. Keep previews inert in compact panes. |
| Open theme preview from Mods | Schema 2 navigation and host palette review | A verified dashboard can open the picker without setting colors or applying a preference |
| Preview host themes | Compiled palettes and atomic preference save | Preview colors without mutating preferences, cancel back to the draft or apply across sessions |
| Revise workflow choices locally | Choice validation and bounded answer history | Preserve field IDs and compatible selections. Restore a displaced choice on undo. |
| Remove a field and undo with its answer | Generated field output and bounded draft history | Preserve custom prose, keep one field minimum and restore preview answers only in memory |
| Select workflow fields by label | Ordered field composition | Skip unrelated collisions, keep choice definitions and reject stale or ambiguous requests without changing the draft |
| Reuse workflow fields | Verified render-only registrations and draft history | Copy field definitions with stable IDs in one undoable revision, excluding live answers, saved defaults and source instructions |
| Mix saved and bundled workflow starters | Starter catalog and verified library | Search both sources, preview a named copy without defaults and reject stale selections |
| Discover workflow starters offline | Versioned catalog and schema 1 drafts | Keep CLI prompts, the Chat guide and wizard drafts aligned with the same bundled designs |
| Plan directly from a workflow pane | Palette snapshots and workflow mission review | Show the action only for a current rendered brief with agent support. Keep Chat drafts untouched. |
| Plan with a saved workflow | Verified render snapshot and mission editor | Review a current brief with the planning request and reject stale forms through final approval |
| Create reusable mission briefs | Bundled schema 1 workflow and local form editor | Preview objective, scope, verification and stop condition locally. Save the blank template only after review. |
| Add selected plan tasks to a saved dashboard | Agent task picker and verified dashboard edits | Preserve marks on return, recheck replies and destination, append once with undo and review before save |
| Curate a plan from multiple agents | Approval-scoped task snapshots | Search by task or agent, mark across searches, resolve disagreements and preview just those rows without sharing replies |
| Combine agent checklists | Shared approval identity and local task boards | Combine visible completed replies from one send. Reject unrelated sessions, retries, changed replies and conflicting statuses. |
| Keep prompt words together | Grapheme-aware editor and adaptive prompt space | Preserve original offsets and visual cursor navigation while wrapping prose at spaces. Keep manifest code wrapping unchanged. |
| Fit comparison prompts to the terminal | Mission planning and shared composer | Keep the whole brief visible at 100×30 and preserve caret and recipients across resizing |
| Plan an engineering mission | Reviewed agent comparisons and checklist previews | Stage an editable planning brief, compare selected replies and turn one checklist into a local board without automatically running tasks |
| Move a Mod to a menu | Contribution inspection and shared registration review | Review the destination and cleared ordering, preserve the assigned key and block stale approvals |
| Discover menu contributions | Versioned menu and shortcut contract | Inspect the host offline, search installed contributions by menu and open management without launching the Mod |
| Discover shortcut assignments | Chat shortcut reviews and registered Mods | Search by Mod or key, offer free digits and stage an editable request by ID. Recheck before staging. |
| Manage Mod launch shortcuts in Chat | Shortcut contract and verified registrations | Set or clear one key after local review, protect stale files, leave Chat focused |
| Mod launch shortcuts | Registered dashboard and render-only workflow schemas | Show digit assignments in searchable F9, reject conflicting and stale registrations, open a pane without invoking a command |
| Open saved Mods alongside Chat | Verified Mod selectors and placement previews | Split the active Chat on any edge without overwriting a named workspace, then undo locally |
| Dock Chat against a visible Mod | Named docking and verified Mod registrations | Resolve one visible dashboard or render-only workflow by name or ID and recheck its file and binding before placement |
| Move Chat and diagnostics together | Validated docking and reversible pane order | Review one compound placement, reuse Output when available and restore prior geometry and live state with one undo.
| Dock Chat beside a named pane | Live layout validation and reversible docking | Preview a specific visible target, reject ambiguous or changed targets and undo the placement.
| Edit a saved workflow from Chat | Verified workflow identity and draft revisions | Preview field edits directly, keep unrecognized requests editable and review the exact change before saving.
| Build custom Status forms | Named workflow preview and reviewed pane replacement | Save a local form, then choose separately whether to bind it to Status.
| Keep generated headings current | Exact generated template matching | Renaming, copying and save suggestions update the generated heading. Later field moves still reorder the brief.
| Arrange form fields | Stable field lookup and local history | Move by name or selection, retain answers and keep custom output templates intact.
| Rename a field in place | Stable form IDs and draft history | Rename by label or current selection. Preserve answers across edits and undo.
| Local preview guidance | Selected form command and current result | Identify local previews, show when actions need reselection and offer result staging only for a current result.
| Named workflow from Chat | Validated text fields and render-only previews | Create an ordered local form in one request, refine it and review saving without a provider.
| Mod contracts in Chat | Host contract snapshot and local guide | Search all six contract families and stage the matching local guide or library without sending data.
| Discover host contracts | Dashboard, form, pane, task and template snapshots | Inspect compatible schemas and metric names in one offline request, without reading installed Mods.
| Select multiple guide metrics | Ordered metric composition | Mark readings across searches and preview them together or draft a request.
| Compose a metric dashboard | Public metric catalog and validated schema 2 previews | Name two or more readings in Chat. Preview in request order and keep individual edits reversible.
| Return to board search | Fresh catalog and task comparison history | Escape from a task list to the same board search. Restore selection by revision and exclude disabled boards.
| Find project boards in Chat | Verified task discovery and saved dashboard search | Find available boards by name or ID and open only those with a requested status. |
| Map imported task statuses | Exact cell matching and local draft history | Replace one custom status with a standard status, inspect the count and review the diff before saving. |
| Local task table repair | Versioned task vocabulary and diagnostic review | Normalize headings and known statuses in one draft change. Reject ambiguous data and unknown statuses. |
| Task capability discovery | Version 1 task contract | Inspect table shape, limits and each task link’s statuses offline. Use the same definitions for agent instructions and task selection. |
| Handoffs from filtered task lists | Shared task query and workflow preview | Use Ctrl+R for a local handoff of matching titles and statuses. Keep filters and unrelated content out of the template. |
| Workflow sharing review | Template export and design review | Clearly identify saved task titles and statuses as part of the template before export or a provider edit. |
| Valid form edit suggestions | Per-revision draft checks | Suggest fields that fit the current template and avoid duplicate names and IDs. |
| Task handoff workflows | Typed task snapshot and render-only form | Turn a saved board status into a local brief with owner, next step and risks. |
| Counts beside task links | Per-revision task summary | Show the matching count when the link fits. Omit it if the table is missing or invalid. |
| Add task status links together | Declarative task destinations and draft history | Add missing links to the board, reveal the edited tab and undo the entire change in one step. |
| Review from a replacement dashboard | Verified pane bindings and task list identity | Ask about selected tasks from a dashboard in a built-in pane. Check the binding and Comparison again before sending. |
| Saved task shortcuts | Schema 2 navigation and shared task scopes | Add a link to Active tasks in a dashboard preview, save it and open the filtered list on the same board. |
| Route task and workflow questions | Shared local comparison parser | Quoted board names keep their original status selection. Malformed requests stay local with a matching example. |
| Return from a task comparison | Task list identity and review navigation | Escape returns to the previous status, search and selection after rechecking the board. |
| Ask agents about filtered tasks | Local search and reviewed task context | Ctrl+K includes all matching rows, checks the saved identity again before dispatch and keeps the search text local. |
| Browse tasks by status | Shared task scopes and saved boards | Start a local list from Chat and search within one status without losing the filter during task actions. |
| Ask agents about one task status | Typed task projections and reviewed comparison | Limit the question to active, pending or completed tasks while retaining source rechecks and recipient approval. |
| Return to the dependency list | Registration snapshots and filtered diagnosis | Restore the query and selected dashboard when possible, rechecking availability after catalog changes. |
| Bound dependency lookup allocations | Short-circuit membership and request-scoped traversal | Stream impact counts without retaining every dependent and snapshot only matching picker rows. |
| Review dependency impact | Local dashboard usage search | Check direct users before unregistering or changing Mod availability from Chat and open Find uses from Manage. |
| Find dashboards that use a Mod | Typed reference discovery and verified diagnosis | Search direct dependents by workflow or dashboard ID, even after a target disappears. |
| Inspect shared metrics before saving | Local catalog and public metric descriptions | Show how each available source maps to host metrics without fetching readings or copying author labels. |
| Combine live metrics from several dashboards | Verified direct sources and bounded projections | Resolve all sources locally, keep their order and preview one reusable Mod. |
| Share metrics with a selected tab | Verified projection sources and tab edits | Choose a named or active tab and keep the source live without copying its labels or controls. |
| Link to saved Mods by name | Verified local workflow and dashboard lookup | Preview a shortcut, add a link to a specific tab or remove a link without copying the target. |
| Repair links from Save Mod | Dependency warnings and draft picker | Return to review with the same name, placement, menu and folder. Escape preserves the original review. |
| Find a replacement by name or ID | Draft repair and local catalog identity | Search across both fields, distinguish duplicate names and apply only the selected match. |
| Repair a dashboard draft in Chat | Catalog checks and reversible link replacements | Select an unavailable dependency and preview a compatible replacement before any write. |
| Page through complete Mod reviews | Visible request and manifest rows | Keep one line of overlap and recalculate on resize in creation, JSON and provider reviews. |
| Check dashboard dependencies before saving | Local catalog resolution and review | Flag unavailable links and metric sources while retaining review of the complete manifest and optional save. |
| Review actual dashboard content | Draft snapshot and reference disclosure | Describe the static data present and list link targets before the full request when they do not fit in the header. |
| Disclose references at design review | Static dependency traversal and draft snapshot | Count unique linked Mod IDs, include inactive tabs and keep the entire request scrollable before sending. |
| Discover dashboard references | Versioned dashboard vocabulary and typed link rules | Report target schemas and projection limits to authors and providers without revealing installed Mods. |
| Recognize conversational Mod requests | Shared Chat and follow-up routing | Stage dashboard and Mod design for review while leaving file requests in normal Chat. |
| Link the bound Status form | Role lookup and workflow navigation | Create a shortcut from Chat or place it on a named tab without knowing the form ID. |
| Return to an open workflow form | Verified workflow links and Status bindings | Reuse an existing form without copying private pane answers into a standalone workflow. |
| Leave a saved form preview without a false warning | Initial field values and draft history | Close directly after browsing while preserving any changed answers, pending edits and redo history. |
| Fit Status form guidance in narrow panes | Local render state and keyboard selection | Keep preview hints readable at 24 columns and show when an updated action needs selection. |
| Edit the bound Status form | Verified binding and revision editor | Open the right form without knowing its name and keep temporary answers out of the preview. |
| Focus a replacement pane | Registered pane identity and layout leaves | Jump from Settings to a form or dashboard already in the layout without resetting its state. |
| Save repeated forms independently | Catalog name and ID checks | Offer an unused numbered title for a new form and select that exact form for binding review. |
| Preserve pane binding selection | Stable pane IDs and registered file identity | Highlight the current binding when browsing, keep explicit resets separate and return to the same pane row. |
| Create a Status form from Chat | Local starter forms and versioned pane contract | Preview a form, save it and review its Status binding separately. Cancel or reject a stale replacement. |
| Close untouched dashboard editors directly | Revision history and instruction state | Mark the original and skip discard only when there are no edits, unsent instructions or redo state. |
| Keep dashboard tabs on direct edit | Live selection and isolated preview state | Preserve nested tabs for standalone and replacement panes while keeping preview navigation independent. |
| Explain the live dashboard selection | Painted pane identity and typed outline | Jump to the selected action or tab without activating it, then return to the same pane. |
| Ask agents about a dashboard component | Typed outline and reviewed question editor | Share a host description only, recheck the source before sending and preserve Chat drafts. |
| Keep the selected dashboard tab when editing | Verified outline position and preview navigation | Open the component’s enclosing tabs and retain them through preview and undo. |
| Stage an edit from an outline | Typed selection and local edit commands | Stage a unique removal without applying it. Reject changed dashboards and preserve drafts. |
| Inspect individual dashboard components | Typed dashboard outline and host capabilities | Select nested items across inactive tabs and check approval behavior without running a command. |
| Repair live metric sources | Dashboard diagnosis and typed draft replacement | Identify missing sources or dashboards with no direct metrics. Replace a source without changing navigation. |
| Edit shared metrics in Chat | Local dashboard lookup and draft history | Resolve an enabled source by name, review its ID and allow removal by ID after uninstall. |
| Reuse live dashboard metrics | Schema 2 metrics references and local catalog | Reload the child without rewriting the parent. Render host metric values only and never inherit controls. |
| Extend a board from a comparison | Focused checklist and saved dashboard picker | Filter by name or ID, recheck both sources and undo the entire addition in one step. |
| Search a comparison table | Focused agent reply and shared table chooser | Open a single table directly or select by heading. Recheck the agent before previewing. |
| Avoid name collisions on save | Local registry and editable save review | Suggest a numbered name for a repeated dashboard, preserve original content and recheck before saving. |
| Create a board from a comparison | Focused agent reply and local checklist preview | Preserve task states and private Chat drafts, and reject changed replies or switched panes. |
| Compare plans for open tasks | Validated task projection and recipient review | Include only unfinished titles and statuses, allow omission and recheck the source at approval. |
| Bound link resolution work | Ordered navigation iterator and per-request results | Avoid full contract copies, preserve fresh status on each scan and measure 1,000 linked dashboards. |
| Find dashboards with broken links | Catalog snapshots and Mod status | Search affected dashboards across the local library and open the repair flow without consulting a provider. |
| Choose replacement links from diagnosis | Live link status and local catalog search | Exclude self and duplicate destinations, reject changed selections and preview a single undoable repair. |
| Repair a dashboard link | Local editor and validated destination replacement | Replace an exact ID in one draft step, preserve its position and undo without writing the file. |
| Assemble a dashboard launcher | Shared local Mod picker and ordered schema 2 links | Search and mark several dashboards, revalidate the selection and preview before saving. |
| Link one dashboard to another | Schema 2 references and live dependency checks | Compose local dashboards by ID, focus an open target and diagnose missing dependencies without triggering actions. |
| Reuse Source in a replacement explorer | Verified file selection and existing layout | Preserve search on a matching pin or follow the selection in an unpinned Source without splitting again. |
| Create a replacement in one conversation | Local template and verified registration | Review the new Mod before saving, then review placement separately without adding a duplicate pane. |
| Replace the project explorer from Chat | Shared pane choices and verified dashboard identity | Stage named replacements for all nine slots and restore the original Project pane with explicit review. |
| Build a Project explorer | Local starter and shared dashboard guide | Preview the file picker link, live project and Git metrics and Runs link offline. Review before saving. |
| Open project files from dashboards | Schema 2 navigation and host source picker | Filter indexed Ferro files and open one beside the dashboard without sharing it or replacing Chat. |
| Add a checklist to an existing board | Verified source and atomic draft revision | Preserve saved work, reject duplicate tasks and undo the full addition in one step. |
| Reply actions in Commands | Latest completed Chat snapshot and local eligibility checks | Offer table and checklist previews when appropriate. Preserve changed drafts and skip repeated Markdown parsing while filtering. |
| Board editing hints | Preview validation outside the paint loop | Suggest a new task with an unused title only when it fits. |
| Checklist display | Literal Markdown markers and shared task validation | Keep check marks, number order and wrapped indentation. Preserve links and the original transcript. |
| Convert a checklist into a board | Completed Chat exchange and validated task template | Preserve checked states and turn a plan into an editable project workspace with separate approval for tests. |
| Pick a reply table | Bounded extraction and source verification | Filter up to 32 table headings and preview only the chosen table from a completed reply. |
| Reuse a reply table | Completed Chat exchange and literal Markdown extraction | Preview one top-level table without copying prose, scanning older replies or sending a request. |
| Build searchable tables from Markdown | Literal paste parser and schema 2 table drafts | Build or extend a local dashboard, reuse one search link, undo the insert and review before saving. |
| Filter by column | Table snapshots and local row search | Combine an exact value with text search and clear it without losing the query. |
| Search tables link | Schema 2 navigation and local table snapshots | Open all saved tables on the originating dashboard. Keep search and row contents local. |
| Search dashboard tables | Validated table snapshots and record reader | Match saved rows across tabs, inspect every column and return to the same filter without sending anything. |
| New task form | Dashboard draft validation | Add the first task from an empty board or press Tab in the task list. Correct duplicate titles before previewing. |
| Project tasks link | Schema 2 navigation and dashboard identity | Search the current saved board from Work. Preserve unrelated drafts through edits and reviewed questions. |
| Ask about a selected task | Task browser and reviewed comparison editor | Choose agents and share one verified row without copying its title into Chat. |
| Browse project tasks | Verified dashboard snapshot and draft history | Search titles and statuses locally, then preview a status change before saving. |
| Responsive dashboard tables | Display widths and row geometry | Wrap long cells, stack narrow fields and keep subsequent actions aligned. |
| Ask agents about a task | Verified single-row context | Share only the selected title and status after recipient and prompt review. |
| Project board | Declarative dashboard template | Create a workspace with task tracking, links to saved workflows, agent controls and verification status. |
| Dashboard tasks | Validated table edits and draft history | Add, start, complete and reopen tasks locally. Reveal the edited row without running commands. |
| Rename a dashboard tab | Targeted edits and history | Preserve shortcut, contents and selection through an exact rename and undo. |
| Assign dashboard tab shortcuts | Named tab selection and validated draft history | Set or clear a shortcut in Chat, then try it in the preview. |
| Preview saved arrangements | Live split geometry with inactive pane labels | Cycle collapsed panes and restore the filtered picker without mounting any content. |
| Replace an unavailable agent | Installed agent roster and portable pane references | Review a separate copy. Refuse ambiguous replacements and recheck the roster before saving. |
| Repair a layout copy | Verified Mod references and portable layout validation | Replace unavailable references in a new saved copy. Refuse stale destinations or changed layouts. |
| Check layout dependencies | Local pane bindings and catalogs | Warn during import and inspect a saved arrangement from Chat without switching layouts. |
| Import a layout from Chat | Strict version 1 decoding and local review | Reject stale files, collisions and ambiguous fields. Register only after approval and open separately. |
| Export a saved layout | Version 1 document and create-only template storage | Review the full layout before writing. Reject changed layouts, unsupported actions and occupied paths. |
| Review before creating a Mod | Host action labels and capability summaries | Inspect form fields, dashboard links and approval requirements. Tab switches to the full manifest. |
| Agent controls in dashboard Mods | Host navigation catalog | Open live status or a blank question without supplying prompt data or triggering dispatch. |
| Compare workflow results | Verified render-only snapshot | Review the rendered result as data and revalidate its source and output at preview and approval. |
| Ask agents from Chat | Local selection and host preview | Stage a question for named or idle agents. Check the roster and draft again before dispatch. |
| Edit a specific dashboard tab | Shared top-level tab resolution | Add metrics, reviewed buttons or navigation links to the selected or named tab without affecting its siblings. |
| Arrange dashboard tabs | Top-level tab edits and verified history mapping | Move named or selected tabs with content and shortcuts intact. Preserve selection across undo of an exact reorder. |
| Compose dashboards as tabs | Bundled, saved and imported design snapshots | Keep the original view, preview the appended tab and undo the entire change in one step. |
| Preview dashboard examples offline | Dashboard contract and local starter catalog | Try every advertised metric, link, button and component without sending a request or executing an action. |
| Test monitor | Public suite outcome, Runs navigation and reviewed test action | Build locally, inspect status and open the reports without adding logs to the dashboard. |
| Review Mod Chat access locally | Version-bound descriptions and registry consent | Show shared details before granting, confirm revocation separately and reject changes since review. |
| Compose a workflow dashboard | Filtered catalog snapshot and typed workflow links | Mark forms across searches, revalidate selected sources and preview links in selection order. |
| Clarify blank workflow inputs | Draft-only field labels and bounded template expansion | Show where values go while editing, preserve real answers and reject oversized renders before joining them. |
| Diagnose and repair workflow links | Shared local dependency resolution and draft navigation | Distinguish missing, disabled, ambiguous and incompatible forms. Retarget a link in place as one reversible edit. |
| Link a dashboard to a workflow | Schema 2 navigation and schema 1 form resolution | Open by stable ID, disable unavailable links and recheck both sources on activation. |
| Browse Mod commands | Local Chat routes and reusable prompt eligibility | Filter examples and stage one for editing without sending it or overwriting a newer draft. |
| Diagnose a Mod | Typed availability from the latest catalog scan | Distinguish registration, provider readiness and Chat grants locally. Open Manage only for a matching source. |
| Local Mod activation | Reviewed catalog registration | Enable or disable a named Mod in Chat, recheck the selection, and keep provider access separate. |
| Workflow history | Shared session design catalog | Compare earlier render-only forms without restoring previous defaults, answers or Chat grants. Reuse current compatible defaults in a reviewed preview. |
| Dashboard history | Session catalog and verified design previews | Compare up to three distinct earlier designs without replaying registrations or commands. Reject stale choices. |
| Compare saved designs | Verified workflow and dashboard previews | Identify Current and Previous at compact widths. Summarize changed form structure without displaying values. Keep review separate from full file restore. |
| Review previous version | Catalog snapshot and checked file replacement | Refuse an F9 restore if the predecessor changes while the confirmation is open, even when current bytes match again. |
| Library search performance | Immutable library snapshot | Reuse search keys and the last result while navigating. Invalidate callbacks on snapshot or menu changes. |
| Workflow links in dashboards | Shared destination catalog and verified local picker | Add or remove a link conversationally. Activate by keyboard or mouse without running a workflow. |
| Workflow file checks | Shared template loader and typed limits | Discover supported versions and validate files offline without installing them or displaying their content. |
| Share a workflow | Versioned form design and reviewed local export | Recheck source, provider and destination at confirmation. Publish a new importable file without defaults or registration data. |
| Import a workflow | Versioned form template and local file review | Validate one render-only design and open an independent editable preview. Require a separate save review. |
| Saved workflow library | Frozen metadata and verified form source | Filter by name or ID, then open only the selected unchanged form. Preserve input without running the form. |
| Workflow variables | Local form edits and template validation | Convert one unique phrase to an empty text field. Preserve answers and reject edits that overlap placeholders. |
| Name a preview | Validated draft history | Change a title locally, keep answers through undo and redo, and check new names against registrations before save review. |
| Workflow prompt reader | Local workflow selection | Inspect an entire instruction, scroll and mark it without selecting covered rows. Return to the same position. |
| Workflow picker redraw | Visible rows and selection lifetime | Reuse fitted labels at one width. Verify marker changes and Unicode rendering cell by cell after scrolling and resizing. |
| Open saved workflows | Verified render-only registration and provider support | Focus an existing form or open one pane. Never submit it. Preserve the draft when the layout is full. |
| Multi-step briefs | Completed Chat prompts and bounded templates | Select steps by keyboard or mouse. Preserve conversation order, reject stale selections and exclude unmarked prompts. |
| Reusable Chat prompts | Completed primary exchanges and local form previews | Choose one user prompt. Keep other turns and attachments out of the template. Review before saving or sharing. |
| Pull request review workflow | Render-only form starter and host sharing controls | Create a reusable brief offline, save it after review, and stage it separately for Chat or comparison. |
| Live request status from Chat | Public phases and read-only menu lifecycle | Answer locally while a reply runs, preserve attachments and follow-ups, and keep prompts and tool output private. |
| Agent monitor navigation | Host-owned Agents menu and live request phases | Open F8 from a verified monitor without starting a request. Show side-agent phases and keep the preview inert. |
| Agent activity | Anonymous workspace request phases | Count reading, searching, tool use, responding, working and stopping separately. Keep prompts and identities out of previews. |
| Preview tab continuity | Named sections and draft history | Follow a unique tab through sibling removal and undo, including nested strips. Clear stale mouse and shortcut targets. |
| Responsive dashboard actions | Component layout and hit testing | Reserve preview rows and disable action targets that cannot display the full command label. |
| Selective section removal | Named dashboard groups and command derivation | Remove a unique section without losing later edits. Reject ambiguous or empty results and preserve undo. |
| Local composition | Add another pack template to a dashboard by title | Retain an independent snapshot through undo and redo. Release the snapshot when the draft closes. |
| Versioned pack export | Verified dashboard source and create-only file review | Stage the destination locally and write a single v1 template after approval. Preserve the default legacy export. |
| Offline pack preflight | Shared template loader and static count report | Validate legacy and versioned packs without installation, provider calls or file contents in output. |
| Offline pack capabilities | Import limits and dashboard schema | Expose the supported formats in human and JSON output. Report write failures and reject extra arguments. |
| Versioned template packs | Pack v1 with dashboard schema 2 and legacy arrays | Validate all templates before preview. Keep default export compatible and reject unsupported versions locally. |
| Builder history rendering | Viewport and palette keyed history cache | Match full wrap output across resizes, errors and edits. Compare allocations with 1 and 20 turns. |
| Local dashboard button edits | Validated action catalog and draft history | Rebuild command declarations, preview without execution and keep save and run approvals separate. |
| Builder paste limits | Shared editor insert result | Warn when pasted input exceeds the limit in instructions and form previews, including pasted line breaks. |
| Typing in dashboard previews | Visible tab shortcuts and the existing instruction editor | Keep the first character, cursor and paste. Preserve form input and shortcut behavior. |
| Discover and compose links | Destination examples and section validation | Stage exact offline starters and prevent ambiguous links without losing undo history. |
| Local link edits | Destination catalog and draft history | Add or remove a named local link without changing commands. Include destinations in the change summary. |
| Declarative navigation | Schema 2 destination catalog and existing pickers | Keep previews inert, verify the current registration on activation and reject external destinations. |
| Mod health dashboard | Schema 2 metrics and cached registration counts | Count each entry once, use the latest successful scan and keep names and errors private. |
| Paused Mods in Chat | Catalog and provider binding status | Search paused entries by name or folder, exclude disabled entries and reject changed selections. |
| Recovery drafts | Paused JSON revision and verified predecessor | Stage the same Mod’s last valid source without writing. Reject stale history and protect concurrent edits on save. |
| Local manifest recovery from Chat | Paused registration and decoder diagnostics | Open the damaged revision at the error. Preserve concurrent edits and require an explicit save. |
| Manifest editor diagnostics | Decoder locations and the existing save path | Jump to exact JSON errors across Unicode text. Clear stale locations after edits and pastes. |
| Provider binding recovery in Chat | Registration, provider selection and existing repair review | Confirm replacement of only the observed binding. Reject stale files and provider switches. |
| Direct dashboard edits | Catalog identity, Chat routing and undoable local changes | Open a known dashboard by name or ID, stage compound requests and review before writing |
| Named dashboard saves | Local review wizard, catalog and section composition | Save two copies of a template with distinct titles, combine them and reject self-import |
| Compact dashboard request | Local two-column groups and draft history | Preserve sections, actions and undo while stacking pairs in narrow previews |
| [Local metric edits](MOD-DASHBOARDS.md#add-a-metric-without-an-agent) | Validated dashboard tree and undo history | Add one missing metric offline, then undo and redo before saving |
| [Offline revisions](MOD-DASHBOARDS.md#edit-the-dashboard-in-front-of-you) | Contextual revisions and local metric edits | Review and save a dashboard change without a provider while preserving stale-file guards |
| [Template composition](MOD-DASHBOARDS.md#combine-dashboard-templates) | Bundled templates and draft validation | Combine dashboards as independently saved sections with one-step undo |
| [Saved sections](MOD-DASHBOARDS.md#use-a-saved-dashboard-as-a-section) | Verified dashboard sources and section composition | Reuse another installed view as an independent, undoable section |
| [Dashboard outline](MOD-DASHBOARDS.md#inspect-a-saved-dashboard) | Validated component tree and verified source | Inspect live bindings and actions across tabs without invoking them |
| [Metric removal](MOD-DASHBOARDS.md#remove-a-live-metric) | Typed metrics and draft validation | Remove a single metric without deleting buttons, tabs or neighboring groups |
| [Metric replacement](MOD-DASHBOARDS.md#replace-a-live-metric) | Typed metrics and draft history | Switch one live binding in place and show the change on undo and redo |
| Git operation | Local Git metadata and the typed dashboard metric catalog | Show the ongoing operation even when HEAD is detached. Verify linked checkouts, refresh and prompt privacy. |
| [Git dashboard](MOD-DASHBOARDS.md#build-a-git-dashboard-beside-chat) | Bundled templates, typed metrics and cached Git metadata | Preview a branch and recent checks beside Chat without running Git |
| [Metric catalog](MOD-DASHBOARDS.md#add-a-metric-by-its-display-name) | Schema 2 bindings and host observations | Recognize compact and discovery names for the same live metric |
| [Design rollback](MOD-DASHBOARDS.md#preview-a-previous-design) | Session history and revision review | Compare the prior view with the installed design before applying it |
| [Local request routing](MOD-DASHBOARDS.md#keep-dashboard-requests-local) | Chat command detection and follow-up editor | Keep local requests out of queued messages and preserve attachments on missing dashboards |
| [Template requests in Chat](MOD-DASHBOARDS.md#start-a-template-transfer-from-chat) | File picker, reviewed export and local request classification | Stage paths without opening or writing files on Chat submission |
| [Template export](MOD-DASHBOARDS.md#export-a-reusable-template) | Verified saved dashboard and portable template validation | Create a reusable local file after review without overwriting another file |
| [Portable template files](MOD-DASHBOARDS.md#open-a-local-template-file) | Bounded local reads and schema 2 validation | Preview a reusable library without installation |
| Interactive local fields | Form contract, draft history and preview controls | Add a toggle or choice and keep selections through redo |
| Form design requests | Shared validator contract and restricted field descriptions | Show supported limits before sending and keep defaults under local control |
| Unnamed layout edits | Layout checkpoints and shortcut navigation | Confirm before discarding edits, including after restore, and clear the warning on successful save |
| Conversational pane replacement | Dashboard lookup and the Settings binding picker | Stage a dashboard or restore the original pane locally and require selection before saving |
| Picker recovery | Frozen choices and visible rejection hints | Keep rejected rows unavailable until reopen, including when the original file returns. Verify at 40×14 with long titles. |
| Pane discovery | Versioned pane slots and provider-specific catalog counts | Show compatible choices and unavailable selections in Chat and Settings at 40×14 |
| Pane contract v1 | Offline capability discovery, Chat, Settings and live restoration | Check nine renderer mappings, reject ambiguous replacements and recover after a valid reload |
| Stable pane bindings | Frozen catalog rows and provider, path and version checks | Keep the highlighted Mod through catalog reordering and reject stale selections before saving |
| Chat move undo | Previous split geometry and live pane identities | Restore the latest conversational move without rolling back form edits or overwriting a reopened layout |
| Chat docking | Local instruction recognition and existing keyboard move preview | Choose a destination, confirm or cancel without sending the request |
| Saved layout navigation | Local layout names, picker and switch review | Search by name and confirm before dropping an unnamed layout or unfinished Status answers |
| Workspace layout saves | Local request recognition and transactional preferences | Review a named layout from Chat, preserving the draft on failure or cancellation |
| Named starters | Bundled schema 1 report and shared name checks | Start a named form from Chat with the same design as the wizard |
| Reuse installed forms | Verified render-only form design and independent draft | Copy a saved form under a new name, edit locally and review before registering |
| Status continuity | Private, in-memory checkpoints and verified form identity | Recover unfinished answers after a comparison or layout undo |
| [Agent monitor](MODS.md#monitor-active-requests) | Primary and side request counts with the dashboard metric contract | Preview and install an offline monitor without sharing conversation data |
| [Form discovery](MODS.md#find-form-mods) | Typed form contract and local catalog | Inspect limits offline and search Chat examples for installed forms |
| Previous form preview | Verified local predecessor, compatible defaults and reviewed revision | Compare designs before restoring, with a warning for changed inputs |
| Reopen saved forms | Verified registration, local draft edits and revision review | Update a render-only form offline and retain access to rollback |
| Local form editing | Schema 1 draft validation and field identity | Add a text field and its output together, with undo and redo |
| Offline form creation | Render-only wizard starters and interactive draft history | Try a greeting or status report in Chat before saving and binding it |
| Status selection from Chat | Local name lookup and shared Status picker | Stage a verified form or the built-in summary for explicit confirmation |
| [Status forms](MODS.md#use-a-form-in-the-status-pane) | Pane bindings and local form rendering | Replace Status with a render-only form while keeping input separate per pane |
| [Saved dashboard picker](MOD-DASHBOARDS.md#find-saved-dashboards) | Catalog snapshots and Manage Mod | Find available dashboards by name or ID without retargeting a stale selection |
| [Dashboard copies](MOD-DASHBOARDS.md#copy-a-saved-dashboard) | Verified catalog identity and template preview | Start an independent draft from an installed dashboard without copying permissions |
| [Metric arrangement](MOD-DASHBOARDS.md#arrange-the-metrics) | Dashboard groups and local revision history | Switch between stacked and horizontal metrics without losing the requested layout on resize |
| [Offline developer checks](MODS-FORMAT.md#check-a-mod-before-loading-it) | Typed capabilities and manifest validation | Let tools inspect the contract and check an unregistered file without a provider |
| [Compatibility guidance](MOD-DASHBOARDS.md#fix-an-unsupported-component) | Capability discovery and manifest validation | Explain unsupported features and keep the last working version available |

## Next milestones

1. **Broader platform coverage.** Add native Linux checks for both architectures and an install matrix for earlier macOS versions. Add each missing tool as its project publishes a compatible CLI.
2. **Review and recovery.** Extend single-file hunk review and undo to multi-file change sets. Verify that an intervening edit invalidates the entire change set.
3. **Extensible workspaces.** Extend reviewed portable workspace controls with conversational shortcuts. Keep private actions outside generated documents.
4. **Agent interoperability.** Add native ACP sessions after the transport supports negotiated session IDs, cancellation and explicit permission handling. The current ACP tool runs an offline transport check. Live chat uses the individual CLI adapters.
