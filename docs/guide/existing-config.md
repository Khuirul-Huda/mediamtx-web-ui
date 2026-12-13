# Existing MediaMTX settings

mtx-ui works next to a `mediamtx.yml` you already have. It changes only what you change in mtx-ui, and it
never removes a path or setting that it did not create.

## What mtx-ui changes

- **Channels you add.** When you add a channel with a source or with **Record**, mtx-ui adds a path to MediaMTX
  and marks the channel as its own. Deleting the channel removes that path again.
- **Server settings you edit.** When you change a value on the **Server** page, mtx-ui sends only that key to
  MediaMTX. Other keys keep their values.
- **Extra settings you add to a channel.** See below.

## What mtx-ui never changes

- Paths that already exist in MediaMTX, from `mediamtx.yml` or from another tool. A channel that points at such a
  path is refused:

  > MediaMTX already has a path named "cam"; mtx-ui only manages paths it creates

  Pick a different path name, or use the path with no source and no record. Such a channel only shows the path;
  mtx-ui leaves its configuration alone.
- Authentication, API and path-list settings. These can only be changed in `mediamtx.yml`.
- Any key you did not change in mtx-ui.

## Changes survive a restart of MediaMTX

MediaMTX forgets changes made through its API when it restarts, and then `mediamtx.yml` applies again. mtx-ui
keeps its own record of every value you changed and writes them back within a minute of the restart.

The **Server** page marks each changed setting with **Changed in mtx-ui**. Select **Restore mediamtx.yml value** to
put the value back to what it was before you changed it.

## Extra settings for a channel

A managed channel can carry more MediaMTX path settings than its source and record. Open the channel form, and in
**Extra MediaMTX settings** add a key and a value. Values are read as JSON when they parse (`5`, `true`, `"text"`),
and as plain text otherwise. The key must be a path setting that MediaMTX knows, and the value must have the same
type as its default.

For example, to run a command when the path starts:

| Key | Value |
|---|---|
| `runOnInit` | `ffmpeg -i rtsp://camera.local/stream -c copy /tmp/cam.ts` |

Only an administrator can add or change a `runOn...` command or `recordPath`: a command runs a program on the
server, and `recordPath` decides where MediaMTX writes files. Other roles can see the channel but cannot change
those settings.

## Limits

- A change to a global setting reloads MediaMTX. Every listener closes and opens again, and the web UI can
  fail for a few seconds.
- A change to a setting of a live path restarts that path. A command set with `runOnInit` is stopped and started
  again.
- A setting that you change in `mediamtx.yml` while mtx-ui holds a different value for it is replaced by the
  mtx-ui value at the next check. To keep the YAML value, restore it in mtx-ui first.
