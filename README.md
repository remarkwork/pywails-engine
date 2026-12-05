# pywails-engine

The [Wails](https://wails.io) based runtime used by [pywails](https://github.com/remarkwork/pywails).

- `cmd/engine` opens a window for an `app.json` and a `web/` folder, found next to the executable, in an embedded payload, or via `--root`.
- `cmd/launcher` (Linux only) starts the engine and, when a system library is missing, shows the install command for the detected distribution.

## Build

Needs Go 1.21+ and Python 3. On Linux also `webkit2gtk-4.1` and `gtk3` with their development headers.

```
python build.py
python build.py --os windows --arch amd64
```

Binaries land in `dist/<os>-<arch>/`.

## Release

Pushing a `v*` tag builds every platform and attaches `engine-<os>-<arch>.zip` files to a GitHub release. The pywails publish workflow downloads those.

## License

MIT
