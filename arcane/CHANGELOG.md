# Changelog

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
