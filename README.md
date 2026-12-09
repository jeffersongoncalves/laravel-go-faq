![Laravel Go FAQ](banners/laravel-go-faq.png)

# Laravel Go FAQ

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-faq?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-faq/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-faq/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-faq/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-faq?style=flat-square)](LICENSE.md)

Translatable FAQs for [Laravel for Go](https://go.laravel.com):

- `faq_categories`: translatable name, unique slug, order, active flag;
- `faqs`: translatable question and answer, optional category (set to null when the category is deleted), order, active flag;
- `Active` / `Ordered` scopes and a locale fallback.

Go port of [jeffersongoncalves/laravel-faq](https://github.com/jeffersongoncalves/laravel-faq).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## How it differs from the PHP package

- spatie/laravel-translatable is replaced by `faq.Translations`, a `map[string]string` stored as the same JSON locale map (`{"en":"..","pt_BR":".."}`), so a database shared with the PHP app reads the same.
- Table names are fixed (`faq_categories`, `faqs`): the PHP `faq.table_names` config is not ported.
- `IsActive` is a `*bool`: `nil` on create keeps the database default (`true`), `new(false)` stores an inactive row.
- Relations are methods: `f.Category(ctx)`, `c.Faqs(ctx)`. The slug route key is `faq.CategoryBySlug(ctx, slug)`. Failures come back as `error`.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-faq
```

```go
import "github.com/jeffersongoncalves/laravel-go-faq"

laravel.Options{
	Packages: []laravel.Package{faq.New()},
}
```

Registering adds the migration and reads the locales.

| Env | Default | What it does |
|---|---|---|
| `APP_AVAILABLE_LOCALES` | | Comma list of the translatable locales, e.g. `en,pt_BR` |
| `APP_LOCALE` | `en` | The only locale when `APP_AVAILABLE_LOCALES` is empty |
| `APP_FALLBACK_LOCALE` | `en` | Tried when a locale has no text |

Override them in code with `faq.New(func(l *faq.Locales) { l.Fallback = "pt_BR" })`.

## Usage

```go
billing := faq.FaqCategory{Name: faq.Translations{"en": "Billing", "pt_BR": "Faturamento"}, Slug: "billing"}
err := model.Create(ctx, &billing)

question := faq.Faq{
	FaqCategoryID: &billing.ID,
	Question:      faq.Translations{"en": "How do I pay?"},
	Answer:        faq.Translations{"en": "With a card."},
	Order:         1,
}
err = model.Create(ctx, &question)

faqs, err := model.Query[faq.Faq]().Scope(faq.Active).Scope(faq.Ordered).Get(ctx)
for _, f := range faqs {
	// "pt_BR" missing → APP_FALLBACK_LOCALE → any non-empty text
	text := f.Question.Translate(ctx, "pt_BR")
}

locales := faq.From(ctx).Locales().Available // for your admin form
```

`Translations` has `Get(locale)` (exact, no fallback), `Set(locale, text)`, `Locales()`, `Translate(ctx, locale)` and `TranslateWith(locale, fallback)` (no app needed). `Active` and `Ordered` work on both models.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
