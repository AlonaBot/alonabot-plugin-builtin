# 0.2.0 - 2026-12-09

## Added

- The plugin can run without Core: after `go run ./cmd/alonabot-plugin-builtin`, type commands such as `/whoami` and `/help` in the terminal. Go programs can also embed it with `embedded.New().Plugin(builtin.New())`. Plain builds and embedded hosts show a text `/help` menu, while installed packages still show the image menu. See [Run directly and embed in a host](https://github.com/AlonaBot/alonabot-plugin-builtin/blob/v0.2.0/docs/development.md#run-directly-and-embed-in-a-host). ([#13](https://github.com/AlonaBot/alonabot-plugin-builtin/pull/13))
- When built with Core 0.6.0, plugin logs are attributed to the matching call and can be viewed per call in management clients. ([#14](https://github.com/AlonaBot/alonabot-plugin-builtin/pull/14), [Core #431](https://github.com/AlonaBot/AlonaBot/pull/431))

## Changed

- **Requires Core v0.6.0**: this version uses component protocol 2.0 and must be upgraded together with Core. ([#12](https://github.com/AlonaBot/alonabot-plugin-builtin/pull/12))
- `/sid` shows only the conversation identity and `/whoami` only the current user's identity and permission role. Copyable SIDs and UIDs are wrapped in `「…」`; platforms with inline code allow one-click copying, and others show the same plain text. ([#6](https://github.com/AlonaBot/alonabot-plugin-builtin/pull/6))
- `/sid` returns `instance:type:chatID[#topic]`, for example `tg1:group:-100123#45`. After upgrading, run `/sid` in the original conversation and replace any old SID saved in external configuration; the `/whoami` UID still uses `platform:userID`. ([#12](https://github.com/AlonaBot/alonabot-plugin-builtin/pull/12))
- Parameter metadata from `commands_list` marks the parameter that receives the remaining text with `RawTail`; clients that read `Variadic` should read `RawTail`. ([#12](https://github.com/AlonaBot/alonabot-plugin-builtin/pull/12))
