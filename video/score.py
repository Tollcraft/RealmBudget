#!/usr/bin/env python3
"""Original score for the RealmBudget launch film.

120 BPM, 14 bars (28.0 s), composed here so the beat grid is exact rather
than estimated. Writes a stereo 48 kHz WAV, the kick-peak grid used to place
UI sound effects, and a measured peak/RMS readout.

    ~/venv/bin/python score.py out/score.wav out/grid.json
"""

import json
import sys
import wave

import numpy as np

SR = 48_000
BPM = 120.0
BEAT = 60.0 / BPM          # 0.5 s
BAR = 4 * BEAT              # 2.0 s
BARS = 14
DUR = BARS * BAR            # 28.0 s
N = int(round(DUR * SR))

rng = np.random.default_rng(7)


def env(n, attack, decay, curve=2.0):
    """Attack/decay envelope in seconds -> array of length n."""
    a = max(1, int(attack * SR))
    d = max(1, n - a)
    e = np.empty(n, dtype=np.float64)
    e[:a] = np.linspace(0.0, 1.0, a, endpoint=False)
    e[a:] = np.exp(-np.linspace(0.0, 1.0, d) * curve)
    return e


def add(buf, t, sig, gain=1.0, pan=0.0):
    """Mix a mono signal into the stereo buffer at time t (seconds)."""
    i = int(round(t * SR))
    if i >= buf.shape[0]:
        return
    n = min(sig.shape[0], buf.shape[0] - i)
    if n <= 0:
        return
    l = gain * (1.0 - max(0.0, pan)) ** 0.5
    r = gain * (1.0 + min(0.0, pan)) ** 0.5
    buf[i:i + n, 0] += sig[:n] * l
    buf[i:i + n, 1] += sig[:n] * r


def sine(f, dur, phase=0.0):
    t = np.arange(int(dur * SR)) / SR
    return np.sin(2 * np.pi * f * t + phase)


def saw(f, dur, phase=0.0):
    t = np.arange(int(dur * SR)) / SR
    x = (t * f + phase) % 1.0
    return 2.0 * x - 1.0


def noise(dur):
    return rng.uniform(-1.0, 1.0, int(dur * SR))


def onepole_lp(x, cutoff):
    """Simple one-pole low pass; cutoff in Hz."""
    a = np.exp(-2 * np.pi * cutoff / SR)
    y = np.empty_like(x)
    acc = 0.0
    for i in range(x.shape[0]):
        acc = (1 - a) * x[i] + a * acc
        y[i] = acc
    return y


def sweep_lp(x, f0, f1):
    """One-pole low pass whose cutoff sweeps from f0 to f1."""
    n = x.shape[0]
    cut = np.geomspace(max(40.0, f0), max(40.0, f1), n)
    y = np.empty_like(x)
    acc = 0.0
    for i in range(n):
        a = np.exp(-2 * np.pi * cut[i] / SR)
        acc = (1 - a) * x[i] + a * acc
        y[i] = acc
    return y


def kick():
    body = sine(52, 0.42) * env(int(0.42 * SR), 0.002, 0.5, 3.4)
    click = noise(0.02) * env(int(0.02 * SR), 0.0005, 0.3, 5.0) * 0.25
    sig = body.copy()
    sig[:click.shape[0]] += click
    return sig * 0.9


def snare():
    body = noise(0.18) * env(int(0.18 * SR), 0.001, 0.4, 4.0)
    tone = sine(190, 0.18) * env(int(0.18 * SR), 0.001, 0.4, 4.0) * 0.35
    return (body * 0.8 + tone) * 0.55


def hat(open_=False):
    d = 0.22 if open_ else 0.045
    sig = noise(d) * env(int(d * SR), 0.0005, 0.4, 5.0 if open_ else 7.0)
    return onepole_lp(sig, 9000) * 0.16


def bass(f, dur, gain=0.5):
    sig = saw(f, dur) * 0.6 + sine(f, dur) * 0.4
    return onepole_lp(sig, 320) * env(sig.shape[0], 0.006, 0.5, 2.2) * gain


def pad(notes, dur, gain=0.1, cutoff=1200.0):
    n = int(dur * SR)
    sig = np.zeros(n)
    for k, f in enumerate(notes):
        det = 1.0 + (k - len(notes) / 2) * 0.0016
        sig += saw(f * det, dur, phase=rng.random()) * 0.5
        sig += saw(f * det * 1.005, dur, phase=rng.random()) * 0.3
    sig = onepole_lp(sig / max(1, len(notes)), cutoff)
    a = env(n, 0.35, 1.0, 1.6)
    rel = np.ones(n)
    r = min(n, int(0.25 * SR))
    rel[-r:] = np.linspace(1.0, 0.0, r)
    return sig * a * rel * gain


def pluck(f, dur=0.5, gain=0.18):
    sig = saw(f, dur) * 0.5 + sine(f, dur * 1.0) * 0.5
    return onepole_lp(sig, 2600) * env(sig.shape[0], 0.002, 0.6, 3.2) * gain


def riser(dur):
    n = int(dur * SR)
    nz = noise(dur)
    sig = sweep_lp(nz, 260, 7200)
    t = np.linspace(0.0, 1.0, n)
    tone = np.sin(2 * np.pi * np.geomspace(180.0, 900.0, n) * t) * 0.25
    return (sig * 0.7 + tone) * (t ** 2.2)


def subhit(dur=1.4):
    return sine(38, dur) * env(int(dur * SR), 0.004, 0.7, 2.4) * 0.9


def impact(dur=2.0):
    n = int(dur * SR)
    crash = sweep_lp(noise(dur), 12000, 1800) * env(n, 0.004, 0.9, 2.0) * 0.35
    return crash + subhit(dur) * 0.6


def tick(f=2100, gain=0.12):
    return sine(f, 0.035) * env(int(0.035 * SR), 0.0005, 0.4, 6.0) * gain


def click(gain=0.16):
    n = int(0.04 * SR)
    return (noise(0.04) * 0.6 + sine(1400, 0.04) * 0.4) * env(n, 0.0005, 0.4, 7.0) * gain


def chime(f, dur=1.1, gain=0.2):
    return (sine(f, dur) + sine(f * 2.0, dur) * 0.4 + sine(f * 3.01, dur) * 0.2) * env(int(dur * SR), 0.004, 0.7, 2.8) * gain


def whoosh(dur=0.6, gain=0.22):
    n = int(dur * SR)
    sig = sweep_lp(noise(dur), 400, 5200)
    t = np.linspace(0.0, 1.0, n)
    return sig * np.sin(np.pi * t) ** 1.6 * gain


# ---------------------------------------------------------------- mixdown
song = np.zeros((N, 2))

A = 220.0
PENTA = [A, 261.63, 293.66, 329.63, 392.0]
CHORDS = [
    [A, 261.63, 329.63],           # Am
    [174.61, 220.0, 261.63],        # F
    [196.0, 246.94, 293.66],        # G
    [220.0, 261.63, 329.63],        # Am
]

# pads, one per bar, chord per 2 bars
for bar in range(BARS):
    chord = CHORDS[(bar // 2) % len(CHORDS)]
    cut = 700.0 if bar < 2 else (1500.0 if bar < 6 else 2400.0)
    add(song, bar * BAR, pad(chord, BAR + 0.6, gain=0.13 if bar < 2 else 0.10, cutoff=cut))

# intro ticks and heartbeat from bar 1
for beat in range(4):
    add(song, beat * BEAT, tick(2400, 0.10), pan=0.2)
for half in range(8):
    add(song, 2 * BAR + half * BEAT / 2, tick(1800, 0.05), pan=-0.3)

# drums
KICKS = []
for bar in range(2, BARS):
    for b in range(4):
        t = bar * BAR + b * BEAT
        add(song, t, kick(), gain=0.85)
        KICKS.append(round(t, 4))

for bar in range(3, BARS):
    for b in range(8):
        t = bar * BAR + b * BEAT / 2
        if bar >= 6 and b % 2 == 1:
            add(song, t, hat(), gain=0.7, pan=0.35)
        elif bar < 6:
            add(song, t, hat(), gain=0.5, pan=0.35)

# snare build bars 5 and 6: 8ths then 16ths
for b in range(8):
    add(song, 4 * BAR + b * BEAT / 2, snare(), gain=0.30 + 0.03 * b)
for b in range(16):
    add(song, 5 * BAR + b * BEAT / 4, snare(), gain=0.34 + 0.035 * b, pan=(-0.2, 0.2)[b % 2])

# bass
BASS_LINE = [A / 2, A / 2, 174.61 / 2, 196.0 / 2]
for bar in range(3, BARS):
    root = BASS_LINE[(bar // 1) % len(BASS_LINE)]
    pattern = [0, 2, 3] if bar >= 6 else [0, 2]
    for b in pattern:
        add(song, bar * BAR + b * BEAT, bass(root * (1.0 if b < 2 else 1.5), BEAT * 0.9), gain=0.55)

# drop at bar 7
add(song, 6 * BAR, riser(1.6), gain=0.30, pan=0.0)
add(song, 7 * BAR, impact(), gain=0.55)
add(song, 7 * BAR, chime(880.0, 1.6, 0.16))

# arpeggio from bar 8
for bar in range(8, 12):
    for s in range(8):
        t = bar * BAR + s * BEAT / 2
        f = PENTA[(s + bar) % len(PENTA)] * 2
        add(song, t, pluck(f, 0.42, 0.11), pan=(-0.4, 0.4)[s % 2])

# second impact at bar 11 (the publish hit)
add(song, 10 * BAR, impact(1.8), gain=0.5)
add(song, 10 * BAR, chime(1174.7, 1.8, 0.13))

# final bar: closing chord and chime
add(song, 12 * BAR, pad([A, 329.63, 440.0], 4.0, gain=0.12, cutoff=2200))
add(song, 13 * BAR, chime(659.25, 2.2, 0.18))
add(song, 13 * BAR + BEAT, subhit(1.6), gain=0.35)

# ---------------------------------------------------------------- sfx
sfx = np.zeros((N, 2))
CUES = [
    (2.0, click(0.20), 0.15),         # wordmark settle
    (4.0, whoosh(0.5, 0.16), 0.0),    # card becomes the realm
    (4.0, tick(2600, 0.10), -0.2),
    (5.0, click(0.16), 0.25),
    (6.0, tick(1700, 0.07), 0.1),
    (8.0, whoosh(0.4, 0.14), 0.0),
    (8.0, click(0.18), 0.2),          # run the check
    (9.0, tick(1500, 0.06), -0.1),
    (10.0, tick(1500, 0.06), 0.1),
    (11.0, tick(1200, 0.10), -0.2),    # row goes over
    (12.0, click(0.20), 0.1),
    (13.0, whoosh(0.35, 0.12), -0.2),  # budget drag
    (14.0, chime(1046.5, 0.9, 0.14), 0.2),  # passes
    (16.0, click(0.18), -0.2),
    (17.0, whoosh(0.3, 0.10), 0.1),
    (18.0, chime(1318.5, 0.8, 0.12), -0.1),  # saving
    (20.0, click(0.22), 0.15),         # publish
    (20.5, tick(2200, 0.09), 0.3),
    (22.0, tick(2200, 0.09), -0.3),
    (24.0, whoosh(0.9, 0.18), 0.0),    # pull back
    (26.0, chime(880.0, 1.2, 0.16), 0.0),
]
for t, sig, pan in CUES:
    add(sfx, t, sig, gain=1.0, pan=pan)

# ---------------------------------------------------------------- master
mix = song * 0.5 + sfx * 0.62
peak = np.max(np.abs(mix))
if peak > 0:
    mix = mix / peak * 0.93

# fade the last 0.4 s so the loop seam is silent at both ends
tail = int(0.4 * SR)
mix[-tail:] *= np.linspace(1.0, 0.0, tail)[:, None]
head = int(0.02 * SR)
mix[:head] *= np.linspace(0.0, 1.0, head)[:, None]

pcm = (np.clip(mix, -1.0, 1.0) * 32767.0).astype("<i2")

wav_path = sys.argv[1] if len(sys.argv) > 1 else "out/score.wav"
grid_path = sys.argv[2] if len(sys.argv) > 2 else "out/grid.json"

with wave.open(wav_path, "wb") as w:
    w.setnchannels(2)
    w.setsampwidth(2)
    w.setframerate(SR)
    w.writeframes(pcm.tobytes())

mono = pcm.astype(np.float64) / 32767.0
rms = float(np.sqrt(np.mean(mono ** 2)))
print(json.dumps({
    "wav": wav_path,
    "duration": DUR,
    "bpm": BPM,
    "beat": BEAT,
    "bars": BARS,
    "peak": round(float(np.max(np.abs(mono))), 4),
    "rms": round(rms, 4),
    "kick_peaks": KICKS[:8],
}, indent=2))

with open(grid_path, "w") as f:
    json.dump({
        "bpm": BPM,
        "beat": BEAT,
        "bar": BAR,
        "bars": BARS,
        "duration": DUR,
        "kick_peaks": KICKS,
        "cues": [c[0] for c in CUES],
    }, f, indent=2)
