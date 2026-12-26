# Notewiz

Live MIDI notation for Omarchy. Play a keyboard and the grand staff writes itself, scrolling as the music arrives.

![Demo score](share/nw1-demo.png)

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/scottfeldman/notewiz/master/install.sh | bash
```

Open the Omarchy app launcher and run Notewiz.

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

