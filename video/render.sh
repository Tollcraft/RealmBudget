#!/usr/bin/env bash
# Render the film in segments, encode each one, then join and mux the score.
#
#   ./render.sh 0 3          segments 0..2 (2 s each)
#   ./render.sh concat       join, mux audio, master
#
# Requirements: node with playwright, ffmpeg on PATH, and the film served at
# http://127.0.0.1:8100/video/film.html (python3 -m http.server 8100).
set -euo pipefail

cd "$(dirname "$0")"

FPS=60
SUB=3
SEG_FRAMES=120          # 2 s of film per segment
SEGMENTS=14
FF=${FF:-ffmpeg}

encode() {
  local n=$1
  local png="out/png/seg$(printf '%02d' "$n")"
  local out="out/segments/seg$(printf '%02d' "$n").mp4"
  mkdir -p out/segments
  "$FF" -y -v error -framerate $((FPS * SUB)) -i "$png/%05d.png" \
    -vf "tmix=frames=${SUB}:weights='1 1 1',select='eq(mod(n\,${SUB})\,${SUB}-1)',setpts=N/(${FPS}*TB),scale=out_color_matrix=bt709:out_range=tv,format=yuv420p" \
    -r "$FPS" -c:v libx264 -preset medium -crf 16 -tune film \
    -color_primaries bt709 -color_trc bt709 -colorspace bt709 \
    -movflags +faststart "$out"
  rm -rf "$png"
  echo "encoded $out"
}

render_range() {
  local a=$1 b=$2
  for ((n = a; n < b; n++)); do
    local from=$((n * SEG_FRAMES))
    local to=$((from + SEG_FRAMES))
    local png="out/png/seg$(printf '%02d' "$n")"
    if [[ -f "out/segments/seg$(printf '%02d' "$n").mp4" ]]; then
      echo "skip $n"
      continue
    fi
    echo "== segment $n ($from..$to)"
    node render.mjs --from "$from" --to "$to" --dir "$png" --sub "$SUB" --fps "$FPS"
    encode "$n"
  done
}

concat() {
  mkdir -p out/segments
  : > out/segments/list.txt
  for ((n = 0; n < SEGMENTS; n++)); do
    echo "file 'seg$(printf '%02d' "$n").mp4'" >> out/segments/list.txt
  done
  "$FF" -y -v error -f concat -safe 0 -i out/segments/list.txt -c copy out/video-silent.mp4
  "$FF" -y -v error -i out/video-silent.mp4 -i out/score.wav \
    -map 0:v:0 -map 1:a:0 -c:v copy -c:a aac -b:a 192k \
    -af "loudnorm=I=-15:TP=-1.2:LRA=11" -shortest -movflags +faststart \
    out/realmbudget-launch.mp4
  "$FF" -v error -i out/realmbudget-launch.mp4 -af ebur128=peak=true -f null - 2>&1 | tail -12 || true
  ls -lh out/realmbudget-launch.mp4
}

case "${1:-}" in
  concat) concat ;;
  *) render_range "${1:-0}" "${2:-$SEGMENTS}" ;;
esac
