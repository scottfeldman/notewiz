# Notewiz

Live MIDI notation for Omarchy. Play a keyboard and the grand staff writes itself, scrolling as the music arrives.

![Demo score](share/screenshot.png)

## Run

```bash
go build -o notewiz ./cmd/notewiz
./notewiz
./notewiz --devices
./notewiz --demo
```

MIDI is taken from the ALSA sequencer that PipeWire publishes. Notewiz subscribes to the keyboard, so LMMS or another program can keep the same input at the same time.

Set the tempo before you play. Notes quantize to sixteenths at that BPM. Hands split at middle C onto treble and bass staves.

## Shortcuts

| Key | Action |
| --- | --- |
| Space or R | Start or pause writing |
| C | Clear the score |
| F | Follow the writing cursor |
| + / − | Zoom |
| ? | Shortcut list |
| Q | Quit |

## Install for this user

```bash
install -Dm755 notewiz ~/.local/bin/notewiz
install -Dm644 share/notewiz.desktop ~/.local/share/applications/notewiz.desktop
install -Dm644 share/notewiz.svg ~/.local/share/icons/hicolor/scalable/apps/notewiz.svg
```

Notewiz then appears in the Omarchy launcher.
