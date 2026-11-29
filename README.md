# BlobCDN

Random SVG blob images you can embed with a single URL.

[![Deploy with Pyo](https://pyo.dev/badge/deploy-dark.svg)](https://pyo.dev/deploy?repo=https://github.com/upsetdev/blobcdn)

## Run locally

Requires Go 1.25 or later.

```sh
go run .
```

The server listens on `http://localhost:3000`. Set `PORT` to use another port.

```sh
PORT=8080 go run .
```

Build and run a container:

```sh
docker build -t blobcdn .
docker run --rm -p 3000:3000 blobcdn
```

You can also run the published image:

```sh
docker run --rm -p 3000:3000 ghcr.io/upsetdev/blobcdn:latest
```

## API

### `GET /blob.svg`

Returns an SVG blob. All query parameters are optional.

| Parameter     | Default      | Description                                  |
| ------------- | ------------ | -------------------------------------------- |
| `seed`        | random       | Reproduce a specific blob. Any string.       |
| `extraPoints` | `4`          | Extra points on top of the base three.       |
| `randomness`  | `6`          | How far points move from the center.         |
| `size`        | `256`        | SVG width and height in pixels.              |
| `fill`        | random color | Hex color without `#`.                       |
| `stroke`      | `none`       | Hex color without `#`.                       |
| `strokeWidth` | `0`          | Stroke width in pixels.                      |

```sh
curl 'http://localhost:3000/blob.svg?seed=hello&size=128&fill=ff0000'
```

The `Blob-Path` response header holds a URL that reproduces that blob. `Blob-Version` is `1.0-dev`, or `<hostname>-<POP_ID>` when `POP_ID` is set.

`HEAD` works the same way. Other methods return `405`, and unknown paths return `404`.

## Examples

<table>
<colgroup>
<col width="25%">
<col width="75%">
</colgroup>
<thead>
<tr>
<th>Example</th>
<th>URL</th>
</tr>
</thead>
<tbody>
<tr>
<td width="25%" align="center"><img src="https://blobcdn.com/blob.svg?seed=hello&size=128" width="128" alt="Default blob"></td>
<td width="75%"><code>https://blobcdn.com/blob.svg?seed=hello</code></td>
</tr>
<tr>
<td width="25%" align="center"><img src="https://blobcdn.com/blob.svg?seed=blobcdn&size=128&fill=ff4d6d&extraPoints=6" width="128" alt="Red blob"></td>
<td width="75%"><code>https://blobcdn.com/blob.svg?seed=blobcdn&fill=ff4d6d&extraPoints=6</code></td>
</tr>
<tr>
<td width="25%" align="center"><img src="https://blobcdn.com/blob.svg?seed=42&size=128&fill=ffd166&stroke=333333&strokeWidth=4" width="128" alt="Outlined blob"></td>
<td width="75%"><code>https://blobcdn.com/blob.svg?seed=42&fill=ffd166&stroke=333333&strokeWidth=4</code></td>
</tr>
</tbody>
</table>

## Development

Run the tests:

```sh
go test ./...
```

Tests cover blob generation, SVG output, query parsing, and HTTP headers using recorded fixtures in `testdata/golden`.

Source layout:

- `main.go`: entry point, `PORT` and `POP_ID` configuration.
- `internal/server`: routes, headers, and response handling.
- `internal/blobs`: seeded blob generation and SVG rendering.
- `internal/js`: number and query string behavior.
- `internal/libm`: math helpers used by blob generation.

## License

[MIT](LICENSE)
