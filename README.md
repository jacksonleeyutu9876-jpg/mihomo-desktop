# Mihomo Desktop

Cross-platform desktop shell for the Mihomo proxy core.

## Development

```bash
npm install
npm run backend
```

In another terminal:

```bash
npm run dev
```

Place the Mihomo executable at `~/.mihomo-desktop/bin/mihomo` (or `mihomo.exe` on Windows), or set `MIHOMO_BIN` to its absolute path.

The Go backend listens on `127.0.0.1:17890`. It starts Mihomo with `~/.mihomo-desktop/config.yaml`.
