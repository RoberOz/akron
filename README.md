# Akron

Free, open-source desktop achievement tracker for Steam (Windows & Linux).

![Akron home page](docs/home.png)

- **Home** – perfect games, achievements unlocked, average completion and games not started at a glance.
- **Perfect Games** – games with every owned achievement set completed (like Steam's "Completed" tab), with the
  date each became 100%. Games that lose their 100% because new achievements or sets were added stay in the list
  as red rows, so you notice them.
- **Almost Perfect** – unfinished games above a threshold (default 80%).
- **Not Started** – games you have never played.
- **Hidden Games** – games you hid from Almost Perfect or Not Started, with the date you hid them.
- Click a game to see the achievements you're still missing, with progress bars (e.g. 4 / 10) where Steam tracks
  them. Hidden achievements stay blank, like on Steam, until you click them.
- Only achievement sets you own count, so achievements from DLC you don't have don't hold a game back.
- Search and sortable columns on every list.
- **Settings** – time zone, date, time and number formats, and *Hide my info* to mask your profile on screen.

Uses only the official Steam Web API with your own key. Results are cached for one day.

## Install

Download the latest version from [Releases](https://github.com/RoberOz/akron/releases/latest).

**Linux** (x86_64, any recent distribution): download `Akron-<version>-x86_64.AppImage` and open it. Nothing else
to install. If it doesn't open, allow it to run first: right-click → *Properties* → *Allow executing file as
program*, or `chmod +x Akron-*.AppImage`.

**Windows** (10 and 11, 64-bit): download `Akron-<version>-x86_64-setup.exe` and run it. It adds Akron to the Start
menu and the desktop, and you can uninstall it from *Settings → Apps*. The installer isn't code-signed yet, so
Windows may say *Windows protected your PC*: click *More info* → *Run anyway*.

When it starts, Akron asks GitHub whether there's a new version and, if so, offers to update itself.

## First start

1. Get a free API key: <https://steamcommunity.com/dev/apikey>
2. Make your Steam profile and **Game details** public.
3. Open Akron and enter your API key and profile link. The key is stored only on your computer
   (encrypted on Windows, owner-only file on Linux).

## Build from source

1. Install [Go](https://go.dev/dl/) 1.25+, [Node.js](https://nodejs.org/) 20.19+ and the Wails CLI:
   ```bash
   go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.0
   ```
   Linux (Debian/Ubuntu) also needs:
   ```bash
   sudo apt install build-essential libgtk-3-dev libwebkit2gtk-4.1-dev
   ```
2. Run:
   ```bash
   wails dev -tags webkit2_41     # development
   wails build -tags webkit2_41   # build to build/bin/
   scripts/build-appimage.sh      # Linux AppImage to build/bin/ (Debian/Ubuntu)
   ```
   On Windows, or on older Linux releases that only have `libwebkit2gtk-4.0-dev`, leave out `-tags webkit2_41`.

## Limitations

- Family Sharing games and some free games aren't returned by Steam, so they can't be counted.
- Games marked private on Steam are skipped.

## License

[MIT](LICENSE)

The Linux AppImage also contains third-party libraries from Ubuntu (GTK, WebKitGTK, GLib and others, mostly
LGPL) under their own licenses, and Akron itself includes Go and npm packages (Wails, Vue and others, MIT/BSD).
Their license texts and source links are inside the AppImage, in `usr/share/doc/`
(`akron/THIRD_PARTY_NOTICES.txt` lists them); run `./Akron-*.AppImage --appimage-extract` to see them. On Windows
they're in the `licenses` folder where Akron is installed.
WebKitGTK is modified only in its built-in paths, so it finds its helper processes inside the AppImage
([scripts/build-appimage.sh](scripts/build-appimage.sh)). The Nunito font is under the
[SIL Open Font License](frontend/src/assets/fonts/OFL.txt).

This project is not affiliated with, endorsed by, or sponsored by Valve Corporation or Steam. Steam and the
Steam logo are trademarks of Valve Corporation.
