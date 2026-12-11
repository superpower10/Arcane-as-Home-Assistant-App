# Changelog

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
