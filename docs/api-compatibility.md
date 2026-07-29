# API compatibility

Research target: 1Panel `dev-v2`, commit `97d383ed122cda6a91a002aa2220c0e3ad9e3fc9` dated 2026-07-28.

Confirmed behavior:

- API authentication uses `1Panel-Timestamp` and `md5("1panel" + API_KEY + timestamp)` in `1Panel-Token`.
- Core mounts its own handlers below `/api/v2/core`; other `/api/v2` requests are proxied to the selected Agent.
- `operateNode` is a query parameter. Core falls back to `CurrentNode`, then the local Agent.
- JSON responses use `{code,message,data}`. Business failures can be returned with HTTP 200 and a non-2xx `code`.
- Website search is `POST /websites/search`; operations use `POST /websites/operate` with `{id,operate}`.
- Container search, inspect and operations are POST endpoints. Logs are real SSE at `GET /containers/search/log` and require `Accept: text/event-stream`.
- Website logs use paged `POST /websites/log/search`; no streaming protocol exists in the inspected Router.
- Installed apps use `/apps/installed/*`; app installation requires a caller-generated Task ID.
- Task statuses are `Executing`, `Success`, `Failed`, and `Canceled`; task search/read routes are `/logs/tasks/search` and `/logs/tasks/read`.
- Node inventory is a Core/Pro capability at `/core/nodes/list`; Community behavior differs.
- Current `1Panel-skills` mappings independently confirm the website, container, installed-app, catalog-app, dashboard, and task-center routes used by this CLI. The CLI additionally uses Router/DTO-only task-log reads and write operations.
- Website, container, and installed-app start/stop/restart handlers are synchronous and return the standard success envelope. App installation is asynchronous and uses a caller-generated Task ID.

Swagger does not include proprietary XPack handler implementations. Node fields are therefore decoded conservatively and unknown fields are ignored. Router, handler and DTO source were used when Swagger descriptions differed or omitted details.

The upstream Core Swagger currently cannot be generated wholesale with `oapi-codegen` 2.4.1: `POST /ai/accounts` references `dto.AgentAccountCreateReq` through an unsupported three-level reference chain, while paths such as `GET /apps/:key` omit parameter schemas. `make generate` reports the incompatibility and leaves the last generated file untouched. Release-specific DTOs used by the CLI are handwritten from Router/Handler source until upstream fixes that schema.
