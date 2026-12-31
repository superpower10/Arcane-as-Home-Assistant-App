# Changelog

<!-- app-release -->
## 1.6.0

- Das Arcane-Image wurde auf [3.6.0](https://github.com/getarcaneapp/arcane/releases/tag/v3.6.0) aktualisiert.

### Änderungen in Arcane 3.6.0

> [!NOTE]
> This release adds SFTP and Google Drive backup destinations, Bitwarden Secrets Manager as a built-in secret provider, an interactive agent installer, authenticator app two-factor sign-in, and a risk score threshold notification. It also makes many performance improvements and fixes a range of crashes, sync issues, and inconsistencies across the UI.

### Features

**Backups, secrets, and GitOps**
- Add SFTP and Google Drive backup destinations (#6049, @kmendell)
- Add Bitwarden Secrets Manager as a built-in secret provider (#6055, @kmendell)
- Set a refresh schedule for each secret provider (#6062, @kmendell)
- Add the `ARCANE_GIT_COMMIT` variable for GitOps compose projects (#6046, @kmendell)
- Add repository auto-discovery sync mode for GitOps (#6103, @friesoft)

**Agents**
- Add an interactive agent installer (#6057, @kmendell)
- Update standalone agent installs from Arcane (#6063, @kmendell)

**Accounts and authentication**
- Support authenticator apps for two-factor sign-in (#6125, @kmendell)
- Show how you sign in on the account page (#6126, @kmendell)
- Sync the user avatar from the OIDC `picture` claim (#6061, @devoc09)

**Images, vulnerabilities, and notifications**
- Remove a single image tag without deleting the image (#6069, @kmendell)
- Show what uses a vulnerable image and whether swarm stack images are current (#6098, @NullishUsername)
- Notify when the risk score reaches a threshold (#6132, @kmendell)
- Show Running when a one-shot service has finished (#6102, @kmendell)

**Interface**
- Show a configurable instance name in the browser title (#6047, @kmendell)
- Use squircle rounded corners across the UI (#6053, @kmendell)
- Add configurable table row action styles (#6056, @kmendell)
- Add INI highlighting and improve Dockerfile highlighting (#6065, @kmendell)

### Performance

**Vulnerabilities**
- Build the risk overview with less CPU and memory (#6086, @kmendell)
- Count dashboard findings from the stored scan totals (#6085, @kmendell)
- Export findings from several agents with one read per agent (#6088, @kmendell)

**Projects, containers, and swarm**
- Make typing in large compose files faster (#6084, @kmendell)
- Count and list projects with fewer file reads (#6076, @kmendell)
- Fetch only the needed rows when listing all agents without a sort (#6077, @kmendell)
- Load only a service's own tasks when opening it (#6071, @kmendell)
- Load project backup options without querying Docker for every project's status (#6075, @kmendell)
- Prune volumes without listing every container each time (#6073, @kmendell)

**Backups, events, and authentication**
- Search large backups with less CPU (#6072, @kmendell)
- Load events from several agents faster on SQLite (#6081, @kmendell)
- Stop hashing the static admin API key every 15 seconds (#6080, @kmendell)
- Check global admins faster on servers with many users (#6079, @kmendell)

**GitOps and agent**
- Use less memory for git syncs from repositories with many tags (#6087, @kmendell)
- Free about 6 MB of API documentation that agents never serve (#6078, @kmendell)

**UI**
- Restyle only the cells when a table row is hovered or selected (#6083, @kmendell)
- Spend less time on styles on table pages and live logs (#6089, @kmendell)

### Bug Fixes

**Security**
- Keep secret provider credentials away from non-admins (#6059, @kmendell)

**Projects and GitOps**
- Finish a redeploy when the old container is already gone (#6051, @kmendell)
- Keep a Git sync running when the page is reloaded (#6054, @kmendell)
- Set initial sync project directory permissions via the host path (#6092, @SaeedNassar)
- Follow `pull_policy` from the compose file in the redeploy dialog (#6113, @kmendell)
- Keep the right fields visible for custom secret providers (#6101, @kmendell)
- Use Docker Hub when the registry URL is empty (#6100, @kmendell)

**Logs**
- Stop Arcane from crashing when a busy log is closed (#6090, @kmendell)
- Keep showing the newest lines while logs stream quickly (#6091, @kmendell)

**Users and analytics**
- Send sign-in and creation times in UTC (#6108, @kmendell)
- Show roles that come from groups (#6110, @kmendell)
- Stop counting source builds as installations (#6123, @kmendell)

**Podman and notifications**
- Show only the pod actions that fit its state (#6116, @kmendell)
- Stop crash alerts when Podman containers are updated (#6117, @kmendell)

**Interface consistency**
- Use the same header on every detail page (#6104, @kmendell)
- Show unavailable agents the same way on every page (#6107, @kmendell)
- Show the same agent status everywhere (#6119, @kmendell)
- Show missing values with the same symbol everywhere (#6105, @kmendell)
- Show dates the same way in every table (#6106, @kmendell)
- Use the same words from the create button to the form (#6121, @kmendell)
- Use correct singular and plural text (#6122, @kmendell)
- Align five visual inconsistencies (#6124, @kmendell)
- Correct five misleading labels (#6115, @kmendell)
- Translate the Swarm menu and open new quadlets without a problem (#6118, @kmendell)

**Dialogs and layout**
- Name the container or image in remove dialogs (#6109, @kmendell)
- Name the item in the remaining confirm dialogs (#6112, @kmendell)
- Keep the sidebar when a page fails to load (#6114, @kmendell)
- Add search to webhooks and remove unused checkboxes on ports (#6120, @kmendell)
- Keep hover cards open when moving into them (#6066, @kmendell)

### Refactoring
- Move tests into the packages folder (d9304a5eb5e2562ff6b8c7029001588b419febf4, @kmendell)
- Simplify derived scope resets in resource list page state (854d369ab562fc6cfc7e459068d3ff5273cfd7e7, @kmendell)
- Publish API types as the `@getarcaneapp/types` package (#6068, @kmendell)



<!-- app-release -->
## 1.5.1

- Das Arcane-Image wurde auf [3.5.1](https://github.com/getarcaneapp/arcane/releases/tag/v3.5.1) aktualisiert.

### Änderungen in Arcane 3.5.1

> [!NOTE]
> This release fixes slow database queries and page loads, makes the interface and forms consistent across the app, and expands the CLI to cover most Arcane features. Registry passwords are now kept off plain HTTP unless a registry is marked insecure.

### Performance

- Load only the active language in the frontend (#5890, @kmendell)
- Compress live streams (#5889, @kmendell)
- Cache static assets on first use (#5888, @kmendell)
- Load release notes only when they are shown (#5891, @kmendell)
- Use time-ordered IDs for metric samples (#5892, @kmendell)
- Stop checking for group tables on every request (#5893, @kmendell)
- Drop database indexes that only slowed down writes (#5894, @kmendell)
- Read only the rows needed for a vulnerability page (#5895, @kmendell)
- Load job statuses in one query (#5896, @kmendell)
- Stop re-reading activities after each write (#5897, @kmendell)
- Halve database statements per scheduled run (#5898, @kmendell)
- Bound reader-connection lifetime in the SQLite read pool (#5880, @robsiera)
- Show database diagnostics (#5989, @kmendell)

### Interface Consistency

- Make confirmations say and show what they do (#5905, @kmendell)
- Give every dialog the same buttons and phone layout (#5904, @kmendell)
- Use the same button style in every dialog and page (#5900, @kmendell)
- Give swarm pages the same header as other detail pages (#5899, @kmendell)
- Show empty, not found and loading states the same way everywhere (#5902, @kmendell)
- Make swarm service pages match container pages (#5901, @kmendell)
- Give create and edit pages the same layout and labels (#5903, @kmendell)
- Line up the environment name with the page title (#5907, @kmendell)
- Use the same icons, menus and form controls everywhere (#5906, @kmendell)
- Say "agent" instead of "environment" (#6032, @kmendell)
- Show `--` and other symbols as typed in logs and editors (#6042, @kmendell)
- Save table options right away (#5944, @kmendell)
- Return lists to page 1 when the environment filter changes (#5926, @kmendell)
- Keep unsaved environment edits when the page refreshes (#5941, @kmendell)
- Start each quadlet page with its own draft (#5937, @kmendell)
- Open form sheets with fresh values (#5923, @kmendell)
- Stop leftover timers from redirecting after you leave a page (#5945, @kmendell)
- Make navigation controls real links (#5946, @kmendell)
- Hide the gray bar track on dashboard stat widgets (#5968, @kmendell)
- Stop table toolbar controls from overlapping (#5984, @kmendell)
- Add comfortable letter spacing to interface text (#5985, @kmendell)
- Stop page headers from squeezing and overlapping on phones (#5986, @kmendell)
- Stop cut-off text in dialogs, panels and menus (#5987, @kmendell)
- Remove backdrop blur from the shell glass to stop scroll flicker (#5982, @kmendell)
- Stop the reclaimable space widget showing loading on background refresh (#6041, @kmendell)
- Allow decimal CPU limits when creating or editing a container (#6044, @kmendell)
- Line up the environment name with the page title (#5907, @kmendell)

### Forms and Validation

- Validate sign-in and account forms with Zod schemas (#5953, @kmendell)
- Use Zod schemas for the Swarm and Podman forms (#5958, @kmendell)
- Validate access forms with their Zod schemas (#5949, @kmendell)
- Use Zod schemas for the image, build and registry forms (#5950, @kmendell)
- Reject cleared number fields in environment settings (#5952, @kmendell)
- Validate container, volume and network forms with their Zod schemas (#5955, @kmendell)
- Validate project and template forms with shared Zod schemas (#5951, @kmendell)
- Validate GitOps, variable and webhook forms with Zod schemas (#5954, @kmendell)
- Validate system settings and widgets with Zod v4 schemas (#5957, @kmendell)
- Leave trimming of form values to the schemas (#5962, @kmendell)
- Type `createForm` on object schemas and map errors with `flattenError` (#5948, @kmendell)
- Stop saving an empty backup retention as "keep all" (#5961, @kmendell)

### Containers, Compose and Projects

- Make "Convert to Compose" output deployable (#5980, @kmendell)
- Keep static IPs when redeploying or editing a container (#5979, @kmendell)
- Keep security options in generated Compose files (#6031, @kmendell)
- Run commands with exec and return their exit code (#6017, @kmendell)
- Keep file owners when renaming volumes and projects (#5978, @kmendell)
- Delete projects whose compose file can't be loaded (#5977, @kmendell)
- Stop reporting finished one-shot containers as failed deploys (#5943, @kmendell)
- Stop project pages from syncing state through effects (#5932, @kmendell)

### Registries, Security and Images

- Fall back to Podman libpod build cache prune on 404 (#5870, @lurui1997)
- Show pruned patched images as removed (#5990, @kmendell)
- Test insecure registries, list every repository and return clear errors (#6021, @kmendell)
- Keep passwords off plain HTTP unless the registry is insecure (#6025, @kmendell)
- Block leftover passwords over plain HTTP (#6027, @kmendell)
- Keep registry passwords out of the image patching config (#6030, @kmendell)
- Stop loading whole images into memory when patching (#6039, @kmendell)
- Keep secrets out of CLI logs, protect files and accept agent names (#6022, @kmendell)

### GitOps and Backups

- Pull `.env` changes in two-way syncs (#5994, @kmendell)
- Keep other projects' file modes in git backups (#5995, @kmendell)
- Remove deleted files from git backups instead of failing (#5996, @kmendell)
- Fail fast when S3 is unreachable and make volume exports downloadable (#6019, @kmendell)

### Swarm and Podman

- Unlock and leave locked swarms, honor autolock and clean up service logs (#6020, @kmendell)
- Use shared components and drop the cards in the swarm panel (#6023, @kmendell)
- Simplify Swarm node reconciliation and drop table remounts (#5934, @kmendell)
- Stop partly running Podman pods, restart the filesystem watcher and keep log indentation (#6024, @kmendell)
- Pull the agent image every time and show the enrollment token format (#6038, @kmendell)

### CLI

- Fail on unknown subcommands (#6002, @kmendell)
- Make command output and errors readable (#6005, @kmendell)
- Stream logs, terminals and live stats (#6003, @kmendell)
- Manage backup history, files, policies and volume contents (#6006, @kmendell)
- Manage swarm clusters, nodes, services and stacks (#6009, @kmendell)
- Manage project backups, revisions and files (#6004, @kmendell)
- Patch images, browse registries and manage vulnerabilities (#6011, @kmendell)
- Manage accounts, groups, MFA and SCIM (#6012, @kmendell)
- Manage agents, plugins, diagnostics, branding and job runs (#6013, @kmendell)
- Manage Podman, GitOps, containers and networks in full (#6015, @kmendell)
- Use the same wording everywhere and watch live diagnostics (#6028, @kmendell)
- Show a working example for `settings set` (#6033, @kmendell)
- Find hidden settings in search and return clear errors (#6029, @kmendell)
- Build swarm node requests in one struct literal (#6035, @kmendell)
- Keep the terminal UI code out of the server binary (#6036, @kmendell)

### Plugins, Updates and Other

- Clarify plugin store install, update and uninstall button labels (#6040, @kmendell)
- Log the names of updated containers (#5993, @Profex)
- Show "Projects whose one-shot containers finish" correctly in deploy status (#5943, @kmendell)
- Publish shared UI components as `@getarcaneapp/ui` (#6018, @kmendell)
- Generate frontend API types from the OpenAPI schema (#6000, @kmendell)
- Deps: bump kit modules for the Podman build and auto-update fixes (#5981, @kmendell)
- Schedule Arcane and CLI next builds every six hours (#5988, @kmendell)

### Frontend Internals

These changes make no visible difference and reduce effects, remounts and proxied state.

- Use SvelteKit 3 APIs in load functions and the app shell (#5910, @kmendell)
- Measure table layout from attachments instead of effects (#5911, @kmendell)
- Use style directives, class arrays and identity keys in shared components (#5918, @kmendell)
- Drive log stream restarts from the stream subscription (#5916, @kmendell)
- Remove needless remounts, mount effects and deep state in shared components (#5915, @kmendell)
- Drop effects from list selection and the activity stream (#5912, @kmendell)
- Use raw state and style directives in sheets and dialogs (#5925, @kmendell)
- Stop proxying state that is only reassigned (#5920, @kmendell, #5935, @kmendell)
- Start OIDC login and build notices without effects (#5917, @kmendell)
- Remove browser guards from code that only runs in the browser (#5919, @kmendell)
- Derive values from props instead of reading them once (#5924, @kmendell)
- Derive selections and filter options on the security and updates pages (#5931, @kmendell)
- Remove state-syncing effects from the project pages (#5932, @kmendell)
- Stop remounting the image, network and volume tables (#5933, @kmendell)
- Start backup discovery and dashboard logs without effects (#5936, @kmendell)
- Use raw state for data that pages only reassign (#5938, @kmendell)
- Resolve links and use style directives on the remaining pages (#5939, @kmendell)
- Use raw state for the remaining table and dialog values (#5947, @kmendell)
- Read the app version from page data (#5956, @kmendell)
- Read app settings from the query cache (#5959, @kmendell)
- Read feature state from the query cache (#5965, @kmendell)
- Read environments from the query cache (#5966, @kmendell)
- Let the session query own sign-in state (#5964, @kmendell)
- Derive selections and filter options on the security and updates pages (#5931, @kmendell)
- Remove browser guards from code that only runs in the browser (#5919, @kmendell)

### Tests and CI

- Shorten the race detector's exit wait in Go tests (#5913, @kmendell)
- Lower linker and compiler memory in Go tests (#5921, @kmendell)
- Reuse migrated databases in the migration tests (#5914, @kmendell)
- Turn off backdrop blur in E2E pages (#5908, @kmendell)
- Run E2E tests on 8 CPU runners (#5922, @kmendell)
- Stop toasts and blur slowing the container and account specs (#5928, @kmendell)
- Shorten the backup restore specs (#5927, @kmendell)
- Skip unused page loads and waits (#5929, @kmendell)
- Create project fixtures through the API (#5930, @kmendell)
- Stop the restore and container specs from retrying (#5940, @kmendell)



<!-- app-release -->
## 1.5.0

- Das Arcane-Image wurde auf [3.5.0](https://github.com/getarcaneapp/arcane/releases/tag/v3.5.0) aktualisiert.

### Änderungen in Arcane 3.5.0

> [!NOTE]
> This release adds plugins (preview), SCIM 2.0 user and group provisioning, a customizable navigation sidebar, and new notification options. It also fixes many issues across backups, Swarm, plugins, and projects, and includes a large round of performance work, especially in the frontend, GitOps, and LDAP sync.

#### Features

### Plugins
- Add plugins and plugin registries (preview) (#5613, @kmendell)
- Let plugins serve HTTP routes through Arcane (#5838, @kmendell)

### Identity, Access, and Variables
- Add SCIM 2.0 user provisioning (#5469, @kmendell)
- Add SCIM 2.0 group provisioning (#5619, @kmendell)
- Add SSH public key export for git credentials (#5474, @kmendell)
- Add built-in `ARCANE_AGENT_NAME` and `ARCANE_AGENT_IP` variables (#5475, @kmendell)
- Show secret provider icons in variables tables (#5754, @kmendell)

### Interface and Notifications
- Add a customizable navigation sidebar (#5757, @kmendell)
- Show published ports in the projects table (#5784, @yurividal)
- Send Discord notifications as embeds colored by severity (#5863, @kmendell)
- Add an "Open Arcane" button to ntfy notifications (#5862, @kmendell)
- Choose ntfy, Gotify, and Pushover priority from severity (#5865, @kmendell)
- Format Matrix messages and allow self-signed homeservers (#5864, @kmendell)

#### Performance

### Frontend
- Use a Set for project selection lookups (#5607, @kmendell)
- Use a Set for group member lookups (#5609, @kmendell)
- Precompute conflicting variable keys in the form sheet (#5610, @kmendell)
- Use raw state for backup file picker pages (#5611, @kmendell)
- Parse attention event timestamps once (#5614, @kmendell)
- Index failed activity groups by ID for job matching (#5612, @kmendell)
- Scan the query cache once when checking updates (#5670, @kmendell)
- Look up taken role environments once per change (#5669, @kmendell)
- Speed up API key bulk selection with a Set lookup (#5665, @kmendell)
- Batch feature refreshes into one store update (#5672, @kmendell)
- Stop reparsing unchanged activity timestamps on every live update (#5663, @kmendell)
- Parse failure times only for dashboard groups that can alert (#5666, @kmendell)
- Parse the env file once per edit for compose variable hovers (#5664, @kmendell)
- Look up selected users and roles by ID instead of scanning every row (#5722, @kmendell)
- Keep backup and environment selection toggles under 2 ms with large lists (#5726, @kmendell)
- Stop rebuilding activity search text on every keystroke (#5727, @kmendell)
- Refresh reconnected environments without waiting on other cooldowns (#5721, @kmendell)
- Stop formatting the day label for every activity row (#5724, @kmendell)
- Stop loading the code editor on every page (#5746, @kmendell)
- Stop building an unused HTML entity table at startup (#5744, @kmendell)
- Open new projects and stacks from a template without waiting twice (#5739, @kmendell)
- Open registry pages about 2x faster by loading details and contents together (#5743, @kmendell)
- Stop reformatting every disk label on each dashboard update (#5750, @kmendell)
- Keep long operation logs fast while they stream (#5751, @kmendell)
- Stop recalculating every environment color for each label (#5790, @kmendell)
- Stop loading the YAML parser on the dashboard (#5793, @kmendell)
- Stop re-measuring the whole network diagram on every container change (#5794, @kmendell)
- Show the login form sooner by loading its data in parallel (#5800, @kmendell)
- Stop restyling everything inside a moved widget, split, or log row (#5802, @kmendell)
- Load project tabs only when they are opened (#5804, @kmendell)
- Stop tables saving unchanged preferences on every visit (#5817, @kmendell)
- Load the containers page with one settings request per environment (#5810, @kmendell)
- Stop the Updating badge border from using CPU while it moves (#5820, @kmendell)
- Build tabs only when they are opened (#5815, @kmendell)

### Backend and Data
- Apply runtime state to environments without extra copies (#5589, @kmendell)
- Use page metadata to bound remote activity fetches (#5588, @kmendell)
- Expire terminal publish seals on lookup and throttle sweeps (#5592, @kmendell)
- Index backup paths in a map for scope checks (#5591, @kmendell)
- Select only needed columns when exporting vulnerabilities (#5596, @kmendell)
- Reuse the stream fingerprint for unfiltered subscribers (#5597, @kmendell)
- Replace reflective DTO mapping in environments (#5599, @kmendell)
- Batch-resolve push recipient permissions (#5593, @kmendell)
- Decrypt global secrets once per sync instead of once per environment (#5662, @kmendell)
- Load all pull counters in one query on the registries page (#5657, @kmendell)
- Speed up live streams for restricted users with sorted ID lookups (#5659, @kmendell)
- Decode resource search responses once, cutting memory by a quarter (#5660, @kmendell)
- Load only the variable providers that apply to each environment (#5668, @kmendell)
- Encode system stats once per sample instead of once per viewer (#5675, @kmendell)
- Build agent resource permissions from actual grants (#5716, @kmendell)
- Decode each shared role permission set once per bulk lookup (#5718, @kmendell)
- Rank top risk findings without sorting every finding (#5711, @kmendell)
- Cut SCIM list encoding allocations when no attributes are filtered (#5713, @kmendell)
- Remove many SCIM group members at once (#5725, @kmendell)
- Load the volume backup policy page without scanning every backup (#5745, @kmendell)
- Load the project backup policy page without scanning every backup (#5791, @kmendell)
- Open backup folders faster by listing files and types together (#5805, @kmendell)
- Load the patching list without reading full scan results (#5818, @kmendell)
- Load only each image's latest patch run on the patch targets page (#5728, @kmendell)
- Open deep pages of the all-images findings list up to 4x faster (#5748, @kmendell)
- Save job progress faster by checking only the run that changed (#5752, @kmendell)
- Coalesce concurrent volume list calls in Docker (#5603, @kmendell)
- Skip container listing in the updater when no records need expansion (#5600, @kmendell)
- Sort scoped container IDs once per update run (#5656, @kmendell)
- Load the templates list without deep-copying each template (#5741, @kmendell)
- Open remote templates one round trip faster (#5797, @kmendell)
- Skip compose parsing for templates without an icon (#5799, @kmendell)
- Log in once per request when reading registry tags and attestations (#5798, @kmendell)
- List webhooks without asking Docker for saved container names (#5795, @kmendell)
- Send one environment status update per burst of health checks (#5813, @kmendell)
- Speed up backend CI tests with sharding and caching (#5753, @kmendell)
- Speed up E2E tests (#5756, @kmendell)

### Projects, GitOps, and Swarm
- Cache registry tag lists per repository during updates (#5602, @kmendell)
- Dedupe volume inspect calls during transfer planning (#5604, @kmendell)
- Cache volume inspects when enriching Swarm service mounts (#5606, @kmendell)
- Find restart dependents in one pass instead of rescanning every service (#5667, @kmendell)
- Resume large project transfers without rescanning received chunks (#5673, @kmendell)
- Stop blocking runtime env readers on an O(n²) secret scan (#5671, @kmendell)
- Inspect each external network once per transfer preflight (#5719, @kmendell)
- Back up edited workspace paths in 3 helper commands instead of one per path (#5717, @kmendell)
- Skip unused file hashes and projects in the GitOps sync list (#5792, @kmendell)
- Stop scanning the whole repository for every backed up file (#5738, @kmendell)
- Load backup history without comparing the whole repo for each commit (#5801, @kmendell)
- Speed up git backups by saving the index once (#5796, @kmendell)
- Check build workspace revision without reading files (#5710, @kmendell)
- List Swarm tasks about 2.5x faster by fetching services, nodes, and tasks in parallel (#5658, @kmendell)
- Load the Swarm stack list about 2x faster by fetching services and engine info in parallel (#5729, @kmendell)
- Load the Swarm nodes page faster by checking 32 agents at a time (#5814, @kmendell)
- Check all agents at once when deleting a git repository or S3 destination (#5816, @kmendell)
- Check environment agents in batches for all-environments pages (#5809, @kmendell)
- Check environment health with fewer status updates (#5813, @kmendell)

### Images, Registries, and Updates
- Check pending images in parallel before an update run (#5747, @kmendell)
- Open the vulnerability all-images findings list faster on deep pages (#5748, @kmendell)
- Look up updates only for untracked Compose containers (#5742, @kmendell)
- Check build and pending updates in parallel where possible (#5747, @kmendell)
- Restore performance on the image patch list by reading less data (#5818, @kmendell)

### LDAP and Authorization
- Match each user's groups to role mappings once per sync (#5715, @kmendell)
- Match each group member once per sync instead of once per group (#5749, @kmendell)
- Skip database writes for LDAP users that did not change (#5740, @kmendell)

### CLI, Podman, and Other
- Find a volume backup by ID without checking every volume (#5812, @kmendell)
- Find names faster by searching agents in parallel (#5811, @kmendell)
- Start, stop, and restart Podman containers without listing them all first (#5819, @kmendell)
- Cut selective restore matching from 22 s to 12 ms (#5712, @kmendell)
- Speed up plugin packaging by packing platforms in parallel (#5803, @kmendell)
- Stop the frontend from loading unused code on startup (#5744, @kmendell)

#### Fixes

### Backups
- Protect Arcane containers during backup and restore (#5645, @kmendell)
- Clean up volume backups when deleting containers (#5640, @kmendell)
- Report remote failures when the manager backup succeeds (#5644, @kmendell)
- Respect the S3 setting during backup retention (#5641, @kmendell)
- Discover more than 32,766 backups on SQLite (#5714, @kmendell)
- Keep the Docker socket proxy running during project backups (#5877, @kmendell)
- Answer 400 for an unknown or repeated backup policy ID (#5638, @jmrplens)
- Mark a system backup that matches no environment as skipped (#5824, @jmrplens)
- Answer 400 when an uploaded volume backup is not a tar.gz archive (#5842, @jmrplens)

### Projects and GitOps
- Prevent directory sync from modifying archived projects (#5643, @kmendell)
- Prevent moving shared directories during project removal and rename (#5646, @kmendell)
- Service updates no longer pull images set to `pull_policy: never` (#5626, @kmendell)
- Let project renames move volumes open in the browser and keep their backup policies (#5686, @kmendell)
- Keep sync variables removed after deleting them from a project's `.env` (#5837, @kmendell)
- Gate git sync actions on GitOps permissions (#5594, @kmendell)
- Keep project-scoped roles inside their own Compose stack (#5882, @kmendell)
- Resolve container references before generating compose files (#5881, @kmendell)
- Match Docker Compose's config hash when a bind source ends in a slash (#5867, @kmendell)
- Answer 404 or 409 when restarting an unknown or busy project (#5855, @jmrplens)
- Refresh git credential counts when repositories change (#5826, @jmrplens)
- Name the failed action when branches or files cannot be read (#5853, @jmrplens)
- Show why repository files could not be browsed (#5707, @jmrplens)
- Keep untouched binary files when saving a Swarm stack (#5700, @jmrplens)
- Keep the last working stack source when a Swarm deploy fails (#5685, @kmendell)
- Keep untouched fields when editing a Swarm service (#5690, @jmrplens)
- Refuse to enroll a second agent on an agent environment's own node (#5695, @jmrplens)
- Cover an agent environment's own node by that environment, not environment 0 (#5655, @jmrplens)
- Create one agent environment per node when asked by hostname (#5846, @jmrplens)
- Verify Quadlet ownership before skipping auto-heal and updates (#5648, @kmendell)
- Skip Quadlet-managed containers during pruning (#5684, @kmendell)
- Stop git backups from using gigabytes of memory (#5835, @kmendell)
- Escape job and Swarm node IDs in remote request paths (#5886, @kmendell)
- Keep the deployed container's environment file and workspace untouched when a save is refused (#5869, @kmendell)
- Leave workspace files untouched when a save is refused (#5869, @kmendell)

### Swarm
- Wait for a stack's stop grace period before removing its resources (#5632, @jmrplens)
- Answer 400 with the reason when a stack cannot be brought down (#5628, @jmrplens)
- Answer 400 with the reason when Docker refuses a service change (#5832, @jmrplens)
- Apply generic resource reservations when deploying stacks (#5731, @jmrplens)
- Keep the mode of global services in the service answer (#5709, @jmrplens)
- Accept configs and secrets created without labels (#5848, @jmrplens)
- Sort tasks, stacks, services, and nodes by the column clicked (#5822, @jmrplens)
- Block self-upgrade of Docker Swarm services (#5704, @kmendell)
- Use the pairing permission for node agent deployment (#5883, @kmendell)
- Replace large group memberships and role assignments on SQLite (#5720, @kmendell)

### Containers, Images, and Prune
- Log lifecycle success after the action succeeds (#5642, @kmendell)
- Drop expired auto-heal restart history for removed containers (#5661, @kmendell)
- Remove scan records for images deleted by system prune (#5624, @kmendell)
- Keep Arcane's tools and Rustic images on every prune path (#5691, @kmendell)
- Stop scheduled pruning from deleting Podman's default network (#5681, @kmendell)
- Drop the update of a tag that moved to another image (#5844, @jmrplens)
- Clear a removed tag's update when checking a single image (#5866, @kmendell)
- Fail container update and bulk start/stop when the action failed in the CLI (#5733, @jmrplens)
- Answer 400 when Docker refuses a request as forbidden (#5636, @jmrplens)
- Answer 400 with the reason when a container or resource reference is invalid (#5887, @kmendell)
- Validate Docker resource references before lookups (#5887, @kmendell)

### Notifications
- Set the title of Gotify and Pushover update notifications (#5702, @jmrplens)
- Escape deployment notifications for Telegram (#5834, @jmrplens)
- Explain Pushover emergency priority (#5860, @kmendell)
- Stop notification sends when the caller cancels or times out (#5861, @kmendell)
- Respect the Gotify header switch and use current shoutrrr TLS keys (#5859, @kmendell)
- Let a saved ntfy provider drop its password and return to the default host (#5734, @kmendell)
- Answer 400 when a notification config has fields of the wrong type (#5651, @jmrplens)
- Stop general settings from saving job schedules that never reach the scheduler (#5687, @kmendell)

### Plugins
- Accept uppercase checksums when installing from a registry (#5764, @kmendell)
- Run after hooks when the user disconnects (#5765, @kmendell)
- Stop plugins from deadlocking Arcane with `syncEnvironment` (#5769, @kmendell)
- Install large plugins over slow connections (#5774, @kmendell)
- Remove uninstalled plugins from disabled agents once enabled (#5777, @kmendell)
- Stop plugins when their permissions are removed from the file (#5771, @kmendell)
- Retry unavailable plugins when settings change (#5775, @kmendell)
- Stop passing Arcane's secrets to plugin processes (#5772, @kmendell)
- Treat an empty `plugins.yaml` like a missing one (#5768, @kmendell)
- Keep hand-edited registries when changing a registry (#5766, @kmendell)
- Keep a plugin running when a request is cancelled mid-write (#5763, @kmendell)
- Stop retrying uninstalls on agents with a different plugin (#5767, @kmendell)
- Remove plugin roles on uninstall and stop recreating deleted ones (#5776, @kmendell)
- Update installed plugins without losing their settings (#5779, @kmendell)
- Group plugin rows and UI across environments (#5786, @kmendell)
- Keep only current-platform plugin binaries on agents (#5787, @kmendell)
- Stop plugin frames from flickering while loading (#5808, @kmendell)

### Dashboard, Metrics, and Environments
- Keep a disconnected stats sampler from overwriting newer stats (#5674, @kmendell)
- Stop disconnected samplers from overwriting the CPU reading (#5723, @kmendell)
- Compare container events with full Temporal.Instant precision (#5851, @tuandinh0801)
- Fit the agent widget at 8x4 and stop showing a future "Last seen" (#5868, @kmendell)
- Keep a remote environment's error status, reason, and field (#5807, @jmrplens)
- Answer 503 with the reason when syncing an unreachable environment (#5630, @jmrplens)
- Answer 400 when a federated credential names an unknown environment (#5653, @jmrplens)
- Delete secret providers scoped only to a deleted environment (#5680, @kmendell)
- Stop losing container samples when Docker stats are slow (#5878, @kmendell)
- Keep variable sync status after resource and backup policy syncs (#5683, @kmendell)
- Load the findings list when environments have thousands of findings (#5836, @kmendell)
- Record cancelled image builds as failed (#5693, @jmrplens)
- Report a failed run when any environment fails in a multi-environment update (#5682, @kmendell)
- Skip target confirmation after a self-update trigger (#5608, @kmendell)
- Recheck owner permissions before running webhook actions (#5647, @kmendell)
- Drop the image pull planner that production never ran (#5625, @kmendell)
- Route all Docker image pulls through one shared pull (#5621, @kmendell)
- Resolve the volume helper image in one shared place (#5622, @kmendell)
- Pull vulnerability-gated updates once (#5623, @kmendell)
- Reuse the image service for local image checks in containers (#5620, @kmendell)
- Pull project images through deployment image operations (#5616, @kmendell)
- Create GitOps-linked projects in one transaction (#5618, @kmendell)
- Block self-redeploy across all update paths (#5617, @kmendell)
- Keep the stats file in place and fail cleanly when a container-level stats read fails (#5878, @kmendell)
- Keep environment-level secret providers scoped to their environment (#5680, @kmendell)
- Delete the unused system prune service method (#5678, @kmendell)
- Use the image pull planner removal and the single shared path for pulls (#5625, @kmendell)
- Decrypt provider state only when needed (#5668, @kmendell)
- Keep Pushover and Gotify titles consistent (#5702, @jmrplens)
- Stop plugin-triggered stats from writing unchanged values (#5675, @kmendell)
- Keep the agent update dialog's log viewer in sync with the operation (#5703, @kmendell)

### Frontend and API
- Remove the "check duplicate" option from network create (#5634, @jmrplens)
- Accept editor autocomplete with Tab (#5679, @kmendell)
- Accept editor autocomplete with Enter (#5875, @kmendell)
- Keep untouched settings when saving a container edit (#5698, @jmrplens)
- Count pasted env lines with an invalid key as unparsed (#5736, @jmrplens)
- Widen the About dialog so the image digest fits (#5788, @kmendell)
- Skip workspace rename when the name is unchanged (#5781, @Mczubi)
- Show why an image upload failed and keep the file (#5830, @jmrplens)
- Keep host temperatures when a single sensor fails (#5782, @GiulioSavini)
- Run admin notifications commands once against the manager (#5828, @jmrplens)
- Fix the WebSocket handlers' request context so they match REST (#5885, @kmendell)
- Escape job and node IDs in remote request paths (#5886, @kmendell)
- Use the pairing permission for node agent deployment (#5883, @kmendell)
- Use the correct request context for WebSocket handlers (#5885, @kmendell)
- Ignore malformed filters in the activity list (#5727, @kmendell)
- Keep a moved sidebar widget's layout stable (#5802, @kmendell)
- Keep the frontend in step with the backend's plugin state (#5770, @kmendell)

#### Refactors and Maintenance
- Use an updated constant with derived values (1f694d0, @kmendell)
- Use class arrays instead of `class:` directives (6677e3b, @kmendell)
- Redesign the agent update dialog with a log viewer (#5703, @kmendell)
- Remove the unused plugin registry setting and message (#5773, @kmendell)
- Handle plugin replies in one place (#5770, @kmendell)
- Delete the unused system prune service method (#5678, @kmendell)
- Drop the image pull planner that production never runs (#5625, @kmendell)
- Document plugin code execution as out of scope in the security policy (#5761, @kmendell)
- Add a vulnerability report template and prefer GitHub advisories (#5884, @kmendell)
- Require the affected package in the vulnerability report template (fb9c617, @kmendell)
- Move the affected package field to a note in the vulnerability template (9bc22af, @kmendell)
- Prune flaky and low-value backend tests (#5874, @kmendell)



<!-- app-release -->
## 1.4.2

- Das Arcane-Image wurde auf [3.4.2](https://github.com/getarcaneapp/arcane/releases/tag/v3.4.2) aktualisiert.

### Änderungen in Arcane 3.4.2

> [!NOTE]
> This release fixes slow paths across the frontend, backend, and database, with most changes reducing redundant queries, repeated lookups, and unnecessary re-renders. It also resolves bugs in agent tunnels, Swarm operations, backups, volumes, secret variables, and API error responses.

### Frontend

- Memoize container table selection lookups (#5496) (@kmendell)
- Compare root revalidation against cached query data (#5498) (@kmendell)
- Apply saved container preferences on first list request (#5501) (@kmendell)
- Share workspace tree grouping and sorting (#5502) (@kmendell)
- Batch diagnostic log updates per animation frame (#5505) (@kmendell)
- Render log HTML lazily per row (#5536) (@kmendell)
- Track container stats history only when needed (#5515) (@kmendell)
- Batch unavailable feature marking across environments (#5514) (@kmendell)
- Batch feature store updates across environments (#5558) (@kmendell)
- Drop feature state for removed environments (#5518) (@kmendell)
- Sweep stale virtualizer item size cache entries (#5517) (@kmendell)
- Use TanStack rowsById for table display entries (#5538) (@kmendell)
- Avoid duplicate row copies in grouped container lists (#5527) (@kmendell)
- Rebuild activities once per snapshot refresh (#5519) (@kmendell)
- Index activities by id during snapshot reconcile (#5545) (@kmendell)
- Cache effective permissions per user snapshot (#5525) (@kmendell)
- Cache parsed compose YAML per editor document (#5528) (@kmendell)
- Reuse shared podman status query on dashboard (#5531) (@kmendell)
- Dedupe podman kube sources with a Set (#5562) (@kmendell)
- Parse SSE stream chunks by line instead of by character (#5557) (@kmendell)
- Match project query events without scanning cache (#5556) (@kmendell)
- Invalidate only affected container update queries (#5544) (@kmendell)
- Invalidate change queries in a single pass (#5560) (@kmendell)
- Invalidate environment settings queries in one pass (#5561) (@kmendell)

### Database and Queries

- Add lower(email) index on users (#5503) (@kmendell)
- Add events environment/severity index (#5511) (@kmendell)
- Add index and union query for recent events by type (#5522) (@kmendell)
- Map event records inline when paginating (#5530) (@kmendell)
- Batch insert events in one query (#5566) (@kmendell)
- Use static SQL for container and project history (#5529) (@kmendell)
- Index vulnerability ignore match columns (#5564) (@kmendell)
- Skip total recount for unfiltered vulnerability list (#5568) (@kmendell)
- Preallocate merged environment page slice (#5500) (@kmendell)
- Prune activity store state for removed activities (#5497) (@kmendell)

### Metrics and Environments

- Batch project ID lookups when sampling container metrics (#5499) (@kmendell)
- Re-query oldest metric sample each prune pass (#5565) (@kmendell)
- Skip relaying unchanged environment change cursors (#5563) (@kmendell)
- Load global admins once per LDAP sync (#5504) (@kmendell)

### Docker, Swarm, and Podman

- Check swarm hostname access once per batch (#5508) (@kmendell)
- Reuse status query for environments selection (#5513) (@kmendell)
- Fetch nodes, networks, and tasks concurrently (#5571) (@kmendell)
- Coalesce concurrent network list calls (#5569) (@kmendell)
- Coalesce concurrent runtime detection probes (#5533) (@kmendell)

### Projects, GitOps, and Templates

- Share status and count persistence (#5540) (@kmendell)
- Reuse planned checkout for bidirectional push (#5535) (@kmendell)
- Share one variable load across sync batches (#5537) (@kmendell)
- Skip unchanged local template syncs (#5506) (@kmendell)
- Share image inspects and skip redundant compose pulls (#5524) (@kmendell)

### Images, Builds, and Vulnerabilities

- Cache source build lookups per container inventory (#5507) (@kmendell)
- Filter protected builds in memory when pruning history (#5520) (@kmendell)
- Cache image platform inspections per scan (#5526) (@kmendell)
- Filter already-patched scans in a single query (#5523) (@kmendell)
- Prioritize unchecked CVEs in EPSS sync query (#5539) (@kmendell)
- Reuse image inventory for environment summary (#5541) (@kmendell)

### Backups and Volumes

- Reuse snapshot listing from repository open (#5510) (@kmendell)
- Use set lookup when discovering known snapshots (#5532) (@kmendell)
- Use map lookups when finding orphaned backups (#5567) (@kmendell)
- Read workspace files into a presized buffer (#5512) (@kmendell)

### Notifications

- Batch scan live activities and delay short ones (#5570) (@kmendell)

### Fixes

- Resolve projects by name before fetching details in the CLI (#5509) (@kmendell)
- Forget agent tunnel state when an environment is deleted (#5543) (@kmendell)
- Send Live Activities for all environments (#5542) (@kmendell)
- Skip client certificate requests for browser TLS handshakes (#5572) (@kmendell)
- Keep secret variables in memory only (#5573) (@kmendell)
- Validate the user form password against the configured minimum length (#5559) (@kmendell)
- Name the manager user when an agent activity is cancelled (#5553) (@jmrplens)
- Refuse an invalid swarm stack name before saving its source (#5547) (@jmrplens)
- Name swarm tasks and report only their real errors (#5549) (@jmrplens)
- Keep the reason when swarm init or leave fails (#5576) (@jmrplens)
- Read the agent's deploy stream in remote project webhooks (#5578) (@jmrplens)
- Ignore idle browse helpers when reporting a volume in use (#5551) (@jmrplens)
- Answer 503 with the reason when a tested environment is unreachable (#5555) (@jmrplens)
- Answer 404 for a backup of a volume that does not exist (#5580) (@jmrplens)
- Answer 409 when a group IdP mapping already exists (#5584) (@jmrplens)
- Upload empty files to the build workspace (#5582) (@jmrplens)



<!-- app-release -->
## 1.4.1

- Das Arcane-Image wurde auf [3.4.1](https://github.com/getarcaneapp/arcane/releases/tag/v3.4.1) aktualisiert.

### Änderungen in Arcane 3.4.1

> [!NOTE]
> This release fixes GitOps sync limits, secret provider refreshes, image update checks, log viewing, S3 uploads, and several platform issues, and it adds a broad set of performance improvements to lists, logs, and database queries.

### GitOps and Secrets

- Apply configured sync limits to existing syncs (#5458) (@kmendell)
- Refresh secret providers on a schedule (#5462) (@kmendell)
- Add a "refresh all providers" button to the secrets page (#5468) (@kmendell)

### Images and Updates

- Check every local image tag alias for updates (#5473) (@kmendell)
- Allow selecting the tools image version (#5471) (@kmendell)

### Logs and Frontend

- Virtualize operation watch log lines to cap memory use (#5476) (@kmendell)
- Resume project watch logs after reconnect (#5477) (@kmendell)
- Hide recovered repeated failures from the attention list (#5464) (@kmendell)

### Agents, Storage, and Platform

- Resync agent variables immediately on tunnel reconnect (#5467) (@kmendell)
- Reclaim leftover actor host registration on startup (#5459) (@kmendell)
- Send MD5 checksums for S3 uploads to support Object Lock (#5470) (@kmendell)
- Report volume workspace ACFS check failures as 503 (#5472) (@kmendell)
- Disable disk usage and stats by default on QNAP Docker (#5466) (@kmendell)
- Copy the scanned map when replacing the compose name cache (#5463) (@kmendell)

### Performance

Backend:

- Add an activity list order index (#5480) (@kmendell)
- Stream vulnerability risk rows instead of loading them all (#5478) (@kmendell)
- Cache slim inspect metrics for container resources (#5481) (@kmendell)
- Bound project runtime image inspections across projects (#5483) (@kmendell)
- Batch user list role, group, and permission queries (#5482) (@kmendell)
- Load image update records for the current page only (#5484) (@kmendell)
- Decode Rustic snapshot listings in a single pass (#5485) (@kmendell)
- Return volume container names in the detail response (#5486) (@kmendell)
- Batch role and group count queries in list endpoints (#5488) (@kmendell)
- Batch image update notified writes (#5489) (@kmendell)
- Reuse the known total when paginating GitOps syncs (#5490) (@kmendell)

Frontend:

- Build log viewer display entries incrementally (#5479) (@kmendell)
- Derive environment store values once (#5487) (@kmendell)



<!-- app-release -->
## 1.4.0

- Das Arcane-Image wurde auf [3.4.0](https://github.com/getarcaneapp/arcane/releases/tag/v3.4.0) aktualisiert.

### Änderungen in Arcane 3.4.0

> [!NOTE]
> This release adds metrics history, host temperature monitoring, threshold alerts, compose revision history with restore, automated image patch refresh and deploy, GitOps drift checks, and notifications for container OOM kills, crashes, and failing health checks. This release also fixes security hardening across API keys, WebSocket origins, webhooks, and project file access, along with registry retry behavior and Podman and Quadlet compatibility.

### Agents and monitoring
- Add metrics history, host usage in the agents list, and threshold alerts (#5254) (@cristhianwon)
- Add a dedicated agent listener and agent URL settings (#5353) (@kmendell)
- Track the swarm manager for worker agents and retire departed ones (#5358) (@kmendell)
- Show live host stats in the agents table (#5363) (@kmendell)
- Let the agents table name column size to its content (#5361) (@kmendell)
- Add host CPU, memory, and disk temperature monitoring (#5354) (@thiagoalcav)
- Notify on container OOM kills, crashes, and failing health checks (#5326) (@Mczubi)
- Report the live swarm state in swarm status (#5372) (@jmrplens)
- Add a dashboard network widget and disk thresholds (#5410) (@kmendell)
- Add column visibility to the dashboard environments table (#5384) (@kmendell)

### Containers and images
- Attach to the container main process terminal (#5355) (@kmendell)
- Add automated image patch refresh and deploy (#5366) (@kmendell)
- Prune the old image after a successful update (#5393) (@kmendell)
- Keep the local image when a service pull fails (#5349) (@kmendell)
- Prevent failed patch deployments from auto-redeploying (#5418) (@kmendell)
- Retry image pulls on registry rate limits (#5412) (@kmendell)
- Use exponential backoff for short registry retry-after values (#5409) (@kmendell)
- Skip the registry fallback on daemon DNS lookup errors (#5364) (@kmendell)

### Projects, GitOps, and backups
- Add compose revision history with restore (#5382) (@kmendell)
- Add GitOps drift checks, git credentials, and webhook targets (#5389) (@kmendell)
- Add a custom commit message and default backup folder for GitOps syncs (#5444) (@kmendell)
- Honor the compose override in directory git syncs (#5350) (@kmendell)
- Push the new branch when the backup commit is empty (#5344) (@kmendell)
- Back up external bind mounts in project backups (#5385) (@kmendell)
- Add external secret sources for variables (#4861) (@kmendell)
- Support the raw env_file format in compose projects (#5443) (@kmendell)
- Stop volume helpers before removing project volumes (#5378) (@jmrplens)
- Create the default builds directory at startup (#5368) (@jmrplens)
- Match exact bind mount options and dotdot-prefixed child paths (#5439) (@751836594)

### Podman and Quadlet
- Add Quadlet preview, journal, and editor checks (#5390) (@kmendell)
- Copy rustic secrets into the secrets volume on Podman (#5351) (@kmendell)
- Reload systemd when a Quadlet unit is not loaded (#5432) (@kmendell)
- Use pod network mode for backup containers on Podman (#5433) (@kmendell)
- Translate group_add keep-groups for Podman compose (#5431) (@kmendell)

### Security and authentication
- Require project export permission to read upload chunks (#5341) (@kmendell)
- Cap generic webhook response body reads (#5343) (@kmendell)
- Invalidate the token cache when passkey MFA changes (#5345) (@kmendell)
- Validate WebSocket origin scheme and host (#5342) (@kmendell)
- Relax scheme checks in WebSocket origin validation (#5416) (@kmendell)
- Block service accounts from interactive-only auth features (#5347) (@kmendell)
- Bind environment API keys to their own environment (#5359) (@kmendell)
- Attribute proxied agent actions to the manager user (#5408) (@kmendell)
- Reject Quadlet edits outside the Podman install directory (#5411) (@kmendell)
- Prevent whitespace from bypassing Trivy token re-entry (#5445) (@kmendell)
- Move generated TLS certs and push signing to ML-DSA-87 (#5365) (@kmendell)
- Handle legacy mobile push keys and surface a repair warning (#5417) (@kmendell)

### Notifications and settings
- Add custom HTML templates for notification emails (#5397) (@cristhianwon)
- Prepend the default scheme to schemeless webhook URLs (#5448) (@751836594)
- Strip S3 endpoint URL schemes case-insensitively (#5449) (@751836594)
- Add build defaults and a panel layout to environment settings (#5399) (@kmendell)
- Revamp automations settings into per-job panels (#5398) (@kmendell)

### User interface
- Link the image on the container detail overview (#5339) (@MaxWang007)
- Link event log resources to their detail pages (#5325) (@Mczubi)
- Redesign the updates overview with an activity chart and failures (#5446) (@kmendell)
- Reorder project tabs and improve the workspace layout on smaller screens (#5383) (@kmendell)
- Prevent the project compose editor from collapsing at high zoom (#5392) (@ptyork)
- Give icon-only buttons accessible names and tooltips by default (#5401) (@ptyork)
- Prevent the update status popover from clipping on narrow screens (#5436) (@kmendell)

### API, logging, and reliability
- Return 400 when an API key, template, or webhook name is missing (#5374) (@jmrplens)
- Keep early cancels of handler activities from being lost (#5371) (@jmrplens)
- Take the sort column from the model field (#5376) (@jmrplens)
- Parse RFC3339 offset timestamps and empty timestamped log lines (#5450) (@751836594)

### Internal
- Migrate git operations to go-git v6 (#5362) (@kmendell)
- Migrate cenkalti/backoff from v5 to v7 (23edf7d) (@kmendell)
- Replace stretchr testify with go-openapi testify (#5388) (@kmendell)
- Bump kit modules and use their consolidated types (#5394) (@kmendell)
- Bump the builds module to v0.6.5 (#5386) (@kmendell)
- Alias internal domain imports as `<domain>Internal` (#5387) (@kmendell)
- Reduce backend test memory by releasing services and DBs (#5360) (@kmendell)



<!-- app-release -->
## 1.3.1

- Das Arcane-Image wurde auf [3.3.1](https://github.com/getarcaneapp/arcane/releases/tag/v3.3.1) aktualisiert.

### Änderungen in Arcane 3.3.1

> [!NOTE]
> This release fixes project deployment and volume handling, along with several storage and container list issues. It also refreshes the UI with new fonts, icons, and consistent page headers.

### Projects

- Honor the `build` directive when deploying projects (#5336) (@kmendell)
- Copy project volumes before moving the project directory (#5330) (@kmendell)

### Containers and Storage

- Keep disk usage fresh and speed up container list paging (#5320) (@kmendell)
- Replace stale Trivy containers that block slot names (#5328) (@kmendell)
- Remove backup progress banners and simplify storage stats (#5321) (@kmendell)

### Releases

- Show the GitHub release notes link when no release is found (#5329) (@kmendell)

### UI

- Use the Mona Sans Display and Mona Sans Mono fonts (#5327) (@kmendell)
- Use the Solar icon set across frontend icons (#5332) (@kmendell)
- Update the Docker brand icon to the simple-icons logo (#5335) (@kmendell)
- Make page header padding and titles consistent (#5337) (@kmendell)



<!-- app-release -->
## 1.3.0

- Das Arcane-Image wurde auf [3.3.0](https://github.com/getarcaneapp/arcane/releases/tag/v3.3.0) aktualisiert.

### Änderungen in Arcane 3.3.0

> [!NOTE]
> This release adds a global quick search palette, a global agent filter, an update history overview, group-by-environment for the containers table, force updates for swarm services and stacks, and backup and restore for PostgreSQL system databases.
> It also fixes a broad set of issues across auto-update, GitOps, swarm, Podman, and authentication, and adds unsaved-changes and confirmation prompts throughout the UI.

### Navigation and search

- Added a global quick search palette that searches all resources, with a sidebar button to open it (#5291, #5295, #5298, @kmendell)
- Added a global agent filter in the sidebar, moved beside the logo as an icon button, with agents toggled individually and the agent column hidden when only one agent exists (#5282, @kmendell; 4467bc598f, 022e7cff6a, @kmendell)
- Filter containers by status from the stat cards (#5286, @kmendell)
- Added group by environment to the containers table and moved group-by options into their own menu (#5296, #5301, @kmendell)
- Apply the environment filter to events and add a clear-all option (#5313, @kmendell)

### Logs and terminals

- Pause log autoscroll when scrolled up (#5285, @kmendell)
- Wrap long log lines instead of overflowing (#5271, @kmendell)
- Raise the log line cap to match the tail setting (#5272, @kmendell)
- Show log search on mobile (#5287, @kmendell)
- Colorize the agent update log viewer (#5297, @kmendell)
- Keep container logs, swarm logs, quadlet logs, and the container shell session across tab switches (#5289, #5312, #5275, @kmendell)
- Keep the server logs stream open past entries it cannot encode (#5251, @jmrplens)

### Updates and images

- Added an overview tab summarizing container update history (#5227, @kmendell)
- Added hover tooltips to the updates trend chart (#5233, @kmendell)
- Show row actions as inline icon buttons and remove the summary stat cards from the updates page (#5200, #5306, @kmendell)
- Show affected stacks and containers for images (#5122, @ahlner)
- Drop deleted containers from Needs attention (#5221, @MaxWang007)
- Flag release-tag agents behind the manager as updatable (#5252, @kmendell)
- Freeze the newest digest and skip opted-out containers in auto-update (#5182, @kmendell)
- Pass image check results into the auto-update apply step (#5235, @kmendell)
- Keep auto-update busy while source updates are pending (#5245, @kmendell)
- Skip up-to-date environments in update all (#5205, @kmendell)
- Pull the latest image tags during redeploy under the missing pull policy (#5230, @kmendell)
- Rebuild Git-built images when their upstream changes (#5218, @EthanC)
- Use Docker daemon registry mirrors for image lookups (#5269, @kmendell)

### Containers and volumes

- Resolve stale network mode when recreating containers (#5274, @kmendell)
- Copy Rustic secrets through a holder volume (#5201, @kmendell)
- Keep Arcane's internal volumes when deleting a container with its volumes (#5250, @jmrplens)
- Keep other instances' volume helpers in the startup cleanup (#5262, @jmrplens)
- Remove another instance's abandoned Rustic secrets volumes (#5284, @jmrplens)
- Cache volume sizes and measure them in the background (#5147, @neurekadev)
- Keep Windows bind mount paths intact in compose loading (#5270, @kmendell)
- Reject unknown system prune modes (#5261, @jmrplens)

### Podman

- Fetch disk usage without the dead state filter (#5198, @kmendell)
- Normalize disk usage image rows (#5231, @kmendell)
- Detect Podman containers and prefer agent labels for self lookup (#5268, @kmendell)

### GitOps

- Added a redeploy policy with a never option (#5202, @kmendell)
- Keep the sync baseline when switching to a descendant branch or when the branch switch check fails (#5232, #5257, @kmendell)
- Name the unwritable projects directory in sync errors (#5234, @kmendell)
- Allow tag updates for bidirectional GitOps projects (#5276, @kmendell)
- Keep git repositories used by gitops syncs when syncing from the manager (#5249, @jmrplens)
- Reject unknown git repository auth settings (#5263, @jmrplens)

### Swarm

- Keep image platforms when a stack update reuses its digest (#5214, @Laval13)
- Decode service update specs with duration nanoseconds (#5228, @kmendell)
- Load global variables and COMPOSE_FILE into stacks, and honor COMPOSE_FILE and env files in stack deploys (#5215, #5240, @Laval13, @kmendell)
- Cap the stack table preference keys and payload size (#5255, @kmendell)
- Added force update for swarm services and stacks (#5314, @kmendell)

### Backups

- Show backup storage statistics on the backups page (#5065, @neurekadev)
- Verify a recovery key against every backup repository (#5112, @neurekadev)
- Back up and restore PostgreSQL system databases (#5316, @kmendell)
- Allow removing S3 destinations whose bucket is gone (#5281, @kmendell)

### Security, authentication, and agents

- Sign agent mTLS and TLS certificates with ML-DSA-87 (#5229, @kmendell)
- Sanitize agent certificate DNS names to a single label (#5267, @kmendell)
- Lock legacy agent CA retirement and end trust on restart (#5253, @kmendell)
- Invalidate the user cache after passkey MFA changes (#5241, @kmendell)
- Sync OIDC name and email on every login (#5256, @kmendell)
- Refuse disabled users before passkey, recovery, and OIDC logins (#5280, @jmrplens)
- Drop the runtime identity in-process instead of re-executing (#5187, @kmendell)
- Enable template registries created without the enabled field (#5279, @jmrplens)

### Unsaved changes and confirmations

- Warn before leaving pages with unsaved edits, including volume, Podman kube and quadlet, and role editors (#5266, #5307, #5311, #5305, @kmendell)
- Guard unsaved group edits and confirm IdP mapping deletes (#5309, @kmendell)
- Confirm before removing mobile notification devices, template registries, and destructive swarm node actions, and before leaving swarm or rotating join tokens (#5273, #5304, #5303, #5302, @kmendell)
- Return to login when cancelling the OIDC MFA challenge (#5308, @kmendell)
- Show pull policy in the project redeploy confirmation (#5290, @kmendell)

### Interface and configuration

- Store UI preferences on the user account in the database (#5193, @kmendell)
- Accept host:port in ARCANE_LISTEN (#5226, @kmendell)
- Adjust shell background and glass tint (#5181, @kmendell)
- Add system font fallbacks before CJK in font stacks (#5188, @kmendell)
- Seed the project editor from cached project detail (#5189, @kmendell)
- Disable editor popups on touch devices (#5288, @kmendell)
- Always name environments in the containerd store warning (#5310, @kmendell)
- Show role and environment names on the account page (#5315, @kmendell)
- Prevent double saves on role edits (#5305, @kmendell)



<!-- app-release -->
## 1.2.1.5

- In der Home-Assistant-Seitenleiste wird wieder das Docker-Symbol angezeigt.
- Basis: [Arcane 3.2.1](https://github.com/getarcaneapp/arcane/releases/tag/v3.2.1).

<!-- app-release -->
## 1.2.1.4

- In der Home-Assistant-Seitenleiste ersetzt ein **A** für Arcane das Docker-Symbol.
- Basis: [Arcane 3.2.1](https://github.com/getarcaneapp/arcane/releases/tag/v3.2.1).

<!-- app-release -->
## 1.2.1.3

- Arcane öffnet sich über **Weboberfläche öffnen** direkt in Home Assistant.
- **In Seitenleiste anzeigen** fügt einen optionalen Arcane-Eintrag hinzu.
- Die Arcane-Anmeldung bleibt aktiv. Remote-Agenten verbinden sich weiterhin über den direkten Manager-Port.
- Basis: [Arcane 3.2.1](https://github.com/getarcaneapp/arcane/releases/tag/v3.2.1).

<!-- app-release -->
## 1.2.1.2

- Die Seitenleisten-Verknüpfung und die Ingress-Startseite wurden entfernt.
- **Weboberfläche öffnen** führt wieder direkt zu Arcane.
- Basis: [Arcane 3.2.1](https://github.com/getarcaneapp/arcane/releases/tag/v3.2.1).

<!-- app-release -->
## 1.2.1.1

- Der Schalter **In Seitenleiste anzeigen** bekam eine Arcane-Verknüpfung für Administratoren.
- Eine Ingress-Startseite öffnete die Arcane-Weboberfläche in einem eigenen Tab.
- Basis: [Arcane 3.2.1](https://github.com/getarcaneapp/arcane/releases/tag/v3.2.1).

<!-- app-release -->
## 1.2.1

- Die App-Versionsnummer wurde auf 1.2.1 angehoben. Die Arcane-Version blieb bei [3.2.1](https://github.com/getarcaneapp/arcane/releases/tag/v3.2.1).
- Das Label **Experimentell** wurde entfernt.
- Neue GitHub-Release-Titel bestehen aus der App-Versionsnummer.

<!-- app-release -->
## 1.0.1

- Die Versionsnummer der Home-Assistant-App wurde von der Arcane-Image-Version getrennt.
- GitHub Actions prüft regelmäßig auf stabile Arcane-Releases und veröffentlicht App-Updates.
- Basis: [Arcane 3.2.1](https://github.com/getarcaneapp/arcane/releases/tag/v3.2.1).

<!-- app-release -->
## 0.9.1

- Das Arcane-Image wurde auf [3.2.1](https://github.com/getarcaneapp/arcane/releases/tag/v3.2.1) aktualisiert. Arcane hat Anmeldung, Agenten und Projektpfade abgesichert sowie Backups, GitOps und die Reaktionszeit der Oberfläche verbessert.

<!-- app-release -->
## 0.9

- Erste Veröffentlichung der Arcane-App für Home Assistant OS mit [Arcane 3.1.1](https://github.com/getarcaneapp/arcane/releases/tag/v3.1.1).
