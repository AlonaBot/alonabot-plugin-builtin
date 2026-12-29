# Use Builtin

Send `/help` in a connected chat. The integrated distribution includes and enables Builtin. For standalone installation, use the component store or the [installation command](../../../README.md#install).

## Browse commands

- `/help` or `/菜单`: browse plugins. `/help 1` opens the first plugin, and `/help 1 1` opens its first command.
- `/help Builtin` uses the display name; `/help builtin whoami` selects a command. Plugin IDs, full command paths, and aliases also work. Number selection takes precedence, then case-insensitive exact, prefix, and substring matches.
- The list is scoped to the current conversation and actor. Numbers can change when visible commands change. Ambiguous matches list candidates with their numbers. Missing fonts, upload failure, or image rejection produce a text menu at the same level.

## Copy an identity

`/sid` reports a session, for example `tg1:group:-100123#45`, and its chat SID without the topic suffix. `/whoami` reports a UID in `platform:userID` form and current permissions. Unsupported rich text falls back to text. To start an Agent conversation, use the official Agent's `/new`.

## Install and update components

Core administrators can manage components in chat:

- `/plugin install <owner/repo>` installs a component from a GitHub release. New components are disabled until you enable them in the WebUI.
- `/plugin update <name or ID>` updates an installed component to its latest version. A component that is already up to date is not restarted. Names match in the same way as in `/help`, and several matches are listed for you to choose from.

Builtin runs these commands, so update Builtin itself in the WebUI.

## Configure or call Builtin

See the [configuration and tool reference](../../reference/en/builtin.md). Set theme/store options in the WebUI. Use [development instructions](../../development/en/README.md) to run the console or verify the image menu.
