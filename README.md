# Akron

Free, open-source desktop achievement tracker for Steam (Windows & Linux).

- **Perfect Games** – games with every owned achievement set completed (like Steam's "Completed" tab).
- **Almost Perfect** – unfinished games above a threshold (default 80%).

Uses only the official Steam Web API with your own key. Results are cached for one day.

## Setup

1. Get a free API key: <https://steamcommunity.com/dev/apikey>
2. Make your Steam profile and **Game details** public.
3. Install [Go](https://go.dev/dl/) 1.25+, [Node.js](https://nodejs.org/) 20.19+ and the Wails CLI:
   ```bash
   go install github.com/wailsapp/wails/v2/cmd/wails@latest
   ```
   Linux (Debian/Ubuntu) also needs:
   ```bash
   sudo apt install build-essential libgtk-3-dev libwebkit2gtk-4.0-dev
   ```

## Run

```bash
wails dev      # development
wails build    # build to build/bin/
```

On first start the app asks for your API key and profile link. The key is stored locally
(encrypted on Windows, owner-only file on Linux).

## Limitations

- Family Sharing games and some free games aren't returned by Steam, so they can't be counted.
- Games marked private on Steam are skipped.

## License

[MIT](LICENSE)

This project is not affiliated with, endorsed by, or sponsored by Valve Corporation or Steam. Steam and the
Steam logo are trademarks of Valve Corporation.
