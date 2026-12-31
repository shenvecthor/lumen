# Changelog

All notable changes to Lumen. Downloads for each version are on the [Releases page](../../releases).

## 2.0.1

- Fixed: the start screen's tagline sat to the left and the hint line overlapped the buttons.
- Fixed: with start screen animation set to Still, some animations still played.
- The heart in About is now a red dot-matrix heart.

## 2.0.0 — the Dot release

- **A new look for the whole app.** Monochrome and flat: pure black, hairline outlines, round white controls and one signal-red accent for the things that matter (the playhead, HDR, errors, search matches). Headings and the wordmark use a dot-matrix display face, labels and numbers a monospace, everything else Space Grotesk. Fonts are bundled, so it looks the same on every PC. Themes are now Black, Charcoal, Graphite and Paper (light).
- **New start screen: Dot matrix.** A circle of dots with a play symbol slowly ripples; it lights up under your pointer, turns into a drop arrow when you drag files in, and scatters outward as your video opens.
- **New icon and logo:** a dot-matrix play symbol in a black circle with a small red dot, on the app, the installer, the taskbar, the menu bar and About.
- **Aperture start screen:** a camera iris that opens onto your video, also new; Simple is restyled to match. The Neon sign and Light orb start screens are retired (if you used one, Lumen switches to Dot matrix), and the WebGL renderer behind the neon sign is gone, so Lumen is smaller.
- **Control bar:** a white play button, a dotted seek track with a red playhead, monospace time and pill-shaped chips.
- **Command palette** (Ctrl+K): type to find and run any command, menu item or setting. Type a time (`12:30`) to jump there, `1.5x` to change speed, or paste a link to play it. Recently used commands come first.
- **Links and streams** (Ctrl+U, or just paste a link anywhere): video and audio files on the web, live streams (HLS, DASH, RTSP, RTMP) and, with the free yt-dlp helper that Lumen downloads when you ask, pages on YouTube, Vimeo, Twitch and many other sites. Live streams show a LIVE badge; a buffering ring shows progress.
- **Mini player** (Ctrl+M, or the new button at the top right): a small, borderless, always-on-top window in the corner of the screen. Drag it anywhere, resize it from the edges; double-click or Esc to go back.
- **Clip export** (Tools → Export clip, Ctrl+Shift+E): save part of a file, from your A–B loop or any range. Original quality in seconds, MP4 (H.264, hardware-encoded where available), animated GIF, or audio only. Clips go to Videos › Lumen clips.
- **HDR:** HDR10, HLG and Dolby Vision videos are played by the extended engine, tone-mapped for ordinary screens and shown as real HDR when Windows HDR is on. Choose the tone mapping and scene-by-scene brightness in Settings → General → HDR.
- **Info strip under the title:** resolution, HDR, video codec and frame rate, audio codec and channels, the engine and the current chapter.
- **Seek bar split into chapters,** with the chapter under the pointer lifted and named in the preview.
- **"Continue from 42:10?"** Reopening a long video offers to resume, with a thumbnail of where you stopped (Enter to resume). Settings → General → *Continue where I stopped*: Ask (new default), Always or Off.
- **Frame-by-frame stepping** (. and ,) is now exact on both engines and also works while playing (it pauses).
- **Settings search:** type in Settings to find any option across all tabs and change it right in the results.
- With Recent files turned on, the start screen offers to continue your last three files.
- Fixed: with the extended engine, clicking the picture didn't pause and double-clicking didn't go fullscreen.
- Settings from 1.x move to the new look (red accent, Space Grotesk, Dot matrix start screen); your theme choice is kept, and Midnight becomes the new pure-black theme.
- The engine (build 2) adds network streaming, LGPL encoders and ffmpeg.exe for clip export, and Lua for the yt-dlp hook. Still LGPL, still built from source in this repository.

## 1.7.0 — plays practically anything

- **Extended engine:** formats Windows' built-in player can't handle now play automatically through a bundled libmpv + FFmpeg engine (LGPL builds, x64 and ARM64): AVI/DivX/Xvid, WMV, MPEG, VOB, TS/M2TS, FLV, HEVC, Dolby Digital, DTS and TrueHD audio, APE, WMA and more, plus Blu-ray and DVD subtitles and full ASS styling. Lumen reads each file's header to pick the engine and says why when it switches.
- Every feature works on both engines: seek previews, chapters, audio and subtitle tracks, subtitle styling, adjustments, EQ, zoom, rotation, ambient light, statistics, snapshots and thumbnails.
- Settings → General → *Playback engine*: Automatic, Always extended, or Built-in only.
- **Installer** (per-user, no admin prompt; Start menu, Open with and Default Apps registration) and **portable zips**, for x64 and ARM64.
- Dropped files now open with their real paths, so they can use the extended engine and folder features.

## 1.6.1

- Fixed a brief flash of the old neon start screen before the simple one appeared.
- The neon glow around buttons, sliders and panels is now off by default (Settings → Appearance, or Shift+G).
- Publisher: Shane Sahadeo, shown in About and in the exe's Properties → Details.

## 1.6 — lighter, and borrowed from MPC-HC

- **Simpler start screen** by default: the logo, the name and the open buttons, with one soft breathing glow and nothing running in the background. The neon sign and light orb remain available in Settings → Appearance.
- **Right-click quick menu** anywhere in the window (also the Menu key / Shift+F10).
- **Movable windows:** drag the adjustments panel, subtitle popup, statistics box and dialogs by their title; double-click the title to put them back.
- **Chapters** in MKV/WebM: seek-bar ticks, names in the seek tooltip, Navigate → Chapters.
- **Smart Next / Previous** (PageDown / PageUp) through chapters, then the playlist, then the folder.
- **Next / previous file in folder** (Ctrl+PageDown / Ctrl+PageUp).
- **Audio track switching** (Ctrl+A).
- **Go to** a time or percentage (Ctrl+G).
- **Statistics** overlay (Ctrl+J).
- **Volume normalization.**
- **Video size 50 / 100 / 200 %** (Alt+1 / 2 / 3).
- **After playback** actions, including sleep, hibernate and shutdown with a cancellable countdown.
- **Favorites** that remember the position (Ctrl+D).
- **Recent files**, opt-in only.
- **M3U / M3U8 playlists**: open and save (Ctrl+S).
- **Save thumbnails** contact sheet (Ctrl+T).
- **Minimal view** (Ctrl+1).
- Configurable speed step.

## 1.5 — GPU neon

- The neon start screen is rendered with WebGL2: real HDR bloom, a wet reflective floor, thousands of GPU spark trails and light that follows the cursor. Quality steps down automatically and falls back to CSS when needed.
- Optimizations: the visualizer stops while paused or minimized; no background blur behind panels and dialogs; lighter ambient light; a much faster playlist for large folders.

## 1.4

- Touchpad pinch-to-zoom now behaves exactly like pinching a web page, anchored under your fingers, with a rubber-band at the limits. The interface itself never zooms.
- No outlines on menus, panels, buttons and dialogs; focus shows as a soft fill or glow.
- New neon-sign start screen.

## 1.3 — light it up

- Pinch to zoom (touchpad, touchscreen, Ctrl+wheel) and moving around when zoomed, with a minimap.
- The window keeps the video's shape while resizing; Shift+F fits the window to the video.
- Faster opening: files opened while Lumen is running go to the existing window; subtitles and previews wait for the first frame.
- Neon look for controls (Off / Soft / Neon).
- New start screen with a breathing orb of light.
- More customization: interface font, seek-by-side double-click, swipe to seek, maximum zoom, and more.

## 1.2 — make it yours

- Subtitles drawn by Lumen inside the picture with a safe edge gap, and a subtitle studio with live preview.
- Themes (Dark, Midnight, Slate, Light) and accent colours.
- Ambient light, video adjustments with presets, aspect, zoom, rotate and mirror.
- 10-band equalizer, volume boost, balance, mono.
- Remappable keyboard shortcuts, configurable control bar and mouse.
- Seek-bar thumbnails, visualizer styles, sleep timer, starting speed and pitch, settings export/import.

## 1.1

- Embedded MKV subtitles (SRT, SSA/ASS, WebVTT).
- Lumen always starts with an empty player.
- Menu bar, Settings, Tools (media information, snapshots, A–B loop, subtitle delay).
- Fullscreen hides the controls, seek bar and cursor.

## 1.0

- First release: a lightweight Windows media player built on Go and Edge WebView2.
