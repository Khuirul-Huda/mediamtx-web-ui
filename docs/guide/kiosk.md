# Kiosk

The **Kiosk** page is a full-window wall of live cameras for a screen on a desk or a wall. Any signed-in user can
open it.

- Show 1, 4, 6 (one large and five small) or 9 cameras at once.
- Pick the cameras and their order with **Cameras**.
- With more cameras than tiles, **Rotate** moves to the next page every 10 or 30 seconds.
- Tap a tile to fill the screen with it, and tap again to go back.
- The controls hide after a few seconds. Move the pointer or tap to bring them back.

## The address keeps the wall

Everything that is shown is in the address, so a reload or a bookmark gives the same wall:

```
#/kiosk?cams=cam/gate,cam/lobby&grid=4&rotate=10&names=1
```

| Parameter | Meaning | Values |
|---|---|---|
| `cams` | Path names in the order shown, separated by commas. Left out: every path. | |
| `grid` | Tiles on a page | `1`, `4` (default), `6`, `9` |
| `rotate` | Seconds before the next page | `0` (off, default), `10`, `30` |
| `names` | Show camera names | `1` (default), `0` |
| `solo` | One camera filling the screen | a path name |

Opening **Kiosk** from the menu shows the wall this browser showed last.

## Staying signed in

A sign-in ends after one hour without requests, and after 12 hours in any case. A wall that does not rotate makes
few requests. After the sign-in has ended, a reload or a reconnect asks you to sign in again, and then returns to
the same wall.

Each tile is its own WebRTC connection, so a wall of nine needs more network and processor than one of four.
