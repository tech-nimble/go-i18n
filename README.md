# go-i18n

[![CI](https://github.com/tech-nimble/go-i18n/actions/workflows/ci.yml/badge.svg)](https://github.com/tech-nimble/go-i18n/actions/workflows/ci.yml)

Lightweight internationalization for Go services built on top of
[`nicksnyder/go-i18n`](https://github.com/nicksnyder/go-i18n), with request
language detection and a Gin middleware.

## Features

- Resolve the active language from `context.Context`, falling back to a default.
- Per-language localizer with automatic fallback to the default language.
- Gin middleware reading `X-Language` / `Accept-Language`.
- Bundle initializer that loads translation files from configured paths.

## Install

```sh
go get github.com/tech-nimble/go-i18n
```

## Configuration

Translation files are JSON named `<lang>.json` (`ru.json`, `kk.json`,
`en.json`). Their paths are read from environment variables:

```
RU_TRANSLATE_RESOURCE_PATH
KK_TRANSLATE_RESOURCE_PATH
```

## Usage

```go
import (
	"github.com/tech-nimble/go-i18n"
	i18ninit "github.com/tech-nimble/go-i18n/initializers/i18n"
)

func main() {
	bundle := i18ninit.Initialize()
	lang := i18n.NewDefault(bundle)

	// Gin middleware
	router.Use(lang /* via */ )

	localize := i18n.NewLocalize(bundle, "ru")
	fmt.Println(localize.Tf("privileges.remain_days_from_day", map[string]any{"Days": "1"}, 1))
}
```

If `templateData` and `pluralCount` are omitted, the `other` form is used.

## Supported languages

Defaults: `ru` (default), `kk`, `en`. Override via `NewLang`.

## License

[MIT](LICENSE) © Nimble Tech
