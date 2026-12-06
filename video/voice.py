#!/usr/bin/env python3
"""Narrate the demo with ElevenLabs, one clip per shot.

Reads ELEVENLABS_API_KEY and ELEVENLABS_VOICE_ID from the environment, writes
video/out/vo/segN.mp3 and segN.wav, and prints each duration. The key is never
printed.
"""
import json
import os
import subprocess
import sys
import urllib.error
import urllib.request
import wave

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = os.path.join(ROOT, "video", "out", "vo")

LINES = [
    "A change that looks harmless can raise what every caller pays. RealmBudget catches it before it ships.",
    "First, the environment. Then a Render that pages nothing. RealmBudget measures gas per call, holds each function to a budget, and lints for the patterns that quietly cost more.",
    "The fix bounds the page at ten items. The same change saved one hundred forty-four thousand five hundred ten gas over two hundred items, and that measurement is in the repo.",
    "Now the deployed board measures its own Publish on the Onyx testnet. It passes a twenty million gas budget, and the report is hashed.",
    "Publishing sends the per-function numbers and the hash, not the full report. The chain keeps one row per realm and publisher.",
    "Here is the entry, from this publisher and this realm. Anyone can re-hash the report and check it without paying for the full report.",
    "Code and board links are in the description.",
]

SETTINGS = {
    "stability": 0.42,
    "similarity_boost": 0.78,
    "style": 0.18,
    "use_speaker_boost": True,
}


def main():
    key = os.environ.get("ELEVENLABS_API_KEY", "")
    voice = os.environ.get("ELEVENLABS_VOICE_ID", "")
    if not key or not voice:
        sys.exit("ELEVENLABS_API_KEY and ELEVENLABS_VOICE_ID must be set")
    os.makedirs(OUT, exist_ok=True)
    ff = os.path.expanduser("~/.local/bin/ffmpeg")

    durations = []
    for i, text in enumerate(LINES, 1):
        body = json.dumps({
            "text": text,
            "model_id": "eleven_multilingual_v2",
            "voice_settings": SETTINGS,
        }).encode()
        req = urllib.request.Request(
            "https://api.elevenlabs.io/v1/text-to-speech/%s" % voice,
            data=body,
            headers={"xi-api-key": key, "Content-Type": "application/json",
                     "Accept": "audio/mpeg"},
            method="POST",
        )
        mp3 = os.path.join(OUT, "seg%d.mp3" % i)
        wav = os.path.join(OUT, "seg%d.wav" % i)
        try:
            with urllib.request.urlopen(req, timeout=120) as r:
                data = r.read()
        except urllib.error.HTTPError as e:
            detail = e.read()[:400].decode("utf-8", "replace")
            sys.exit("segment %d failed: HTTP %s %s" % (i, e.code, detail))
        with open(mp3, "wb") as f:
            f.write(data)
        subprocess.run([ff, "-y", "-v", "error", "-i", mp3, "-ar", "44100",
                        "-ac", "1", wav], check=True)
        with wave.open(wav) as w:
            dur = w.getnframes() / w.getframerate()
        durations.append(dur)
        print("seg%d %.2fs" % (i, dur), flush=True)

    with open(os.path.join(OUT, "durations.json"), "w") as f:
        json.dump(durations, f, indent=1)
    print("total %.2fs" % sum(durations))


if __name__ == "__main__":
    main()
