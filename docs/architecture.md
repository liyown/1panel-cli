# Architecture

`cmd` owns Cobra flags and delegates to `internal/service`, `internal/api`, `internal/config`, `internal/prompt`, and `internal/output`. The service layer owns DTO-aware orchestration and exact-match resolution. The API client signs every request, unwraps 1Panel response envelopes, applies `operateNode`, and provides separate bounded JSON and unbounded context-controlled streaming clients. Credentials use Keychain with a permission-checked file fallback.
