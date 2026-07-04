# gojsonfmt

Pretty-print or minify JSON from files or stdin.

## Install

```sh
go install ./...
```

Or build a local binary:

```sh
go build -o gojsonfmt .
```

## Usage

```sh
gojsonfmt data.json        # pretty-print
cat data.json | gojsonfmt -m  # minify
```

## License

MIT
