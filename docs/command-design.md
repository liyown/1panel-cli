# Command design

Supported command groups:

- `version` with optional server information
- `context add/list/get/use/current/set/remove`
- `node list/get/status`
- `website list/get/start/stop/restart/logs`
- `container list/get/inspect/stats/start/stop/restart/logs`
- `app search/list/get/start/stop/restart/install`
- `task list/get/logs/wait`
- raw `api get/post/put/patch/delete`
- `completion bash/zsh/fish/powershell`

Commands accept exact resource names or IDs. Resolution never selects a fuzzy match and duplicate names fail with an actionable ambiguity error. `--node` is applied before lookup so a resource on another node cannot be selected accidentally.

Query output goes through one printer. JSON and YAML preserve DTO field structure, `name` emits one resource identifier per line, and templates use Go `text/template`. Diagnostics never share stdout.

Not currently exposed: website creation/deletion/HTTPS mutation, application deletion, container cleanup, and other destructive APIs outside the requested MVP. Before those commands are added they must use `internal/prompt`, provide `--yes` and `--dry-run`, and reject non-interactive execution without explicit confirmation.

Website log follow and since filtering are explicitly unsupported because the inspected V2 Router only exposes paged JSON. Container logs use the actual SSE protocol.
