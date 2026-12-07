# alonabot-plugin-builtin 0.1.2 - Unreleased

### Changed

- Command permissions and component directories use the SDK category packages ([Core #384](https://github.com/AlonaBot/AlonaBot/pull/384)).
- Upgrade to the protocol 2.0 SDK for AlonaBot 0.6.0. The four Agent tools register independently and retain their existing JSON RPC routes and permissions. Build with a matching `alonabot` CLI and run with AlonaBot 0.6.0 Core.
- `/sid` now returns `instance:type:chatID[#topic]`, for example `tg1:group:-100123#45`. After upgrading, run `/sid` in the original conversation to replace any old SID saved in external configuration. The `/whoami` UID still uses `platform:userID`.
- Parameter metadata from `commands_list` uses `RawTail` to mark the parameter that receives the remaining text. Clients that read `Variadic` should read `RawTail`.
