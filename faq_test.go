package faq_test

import (
	"slices"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/jeffersongoncalves/laravel-go-faq"
)

func newApp(t *testing.T) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{faq.New()},
	}, laraveltest.Env(map[string]string{
		"DATABASE_URL":          "sqlite::memory:",
		"APP_AVAILABLE_LOCALES": "en,pt_BR",
	}), laraveltest.RefreshDatabase)
}

func create[T any](t *testing.T, client *laraveltest.Client, m T) T {
	t.Helper()
	if err := model.Create(client.Context(), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func ids[T any](items []T, id func(T) int64) []int64 {
	out := []int64{}
	for _, i := range items {
		out = append(out, id(i))
	}
	return out
}

func TestTranslationsFallBackToTheFallbackLocaleThenAnyValue(t *testing.T) {
	tr := faq.Translations{"en": "Billing", "pt_BR": "Faturamento"}
	if tr.TranslateWith("pt_BR", "en") != "Faturamento" || tr.TranslateWith("es", "en") != "Billing" {
		t.Error("requested, then fallback")
	}
	if (faq.Translations{"pt_BR": "Faturamento", "en": ""}).TranslateWith("es", "en") != "Faturamento" {
		t.Error("any non-empty value")
	}
	if (faq.Translations{}).TranslateWith("en", "en") != "" {
		t.Error("empty")
	}
}

func TestTranslationsStoreThePHPJSONShape(t *testing.T) {
	tr := faq.Translations{}
	tr.Set("pt_BR", "Olá").Set("en", "Hi")
	if v, _ := tr.Value(); v != `{"en":"Hi","pt_BR":"Olá"}` {
		t.Errorf("value = %v", v)
	}
	if !slices.Equal(tr.Locales(), []string{"en", "pt_BR"}) {
		t.Errorf("locales = %v", tr.Locales())
	}
}

func TestLocalesFromEnv(t *testing.T) {
	l := faq.LocalesFromEnv(config.NewEnv(map[string]string{"APP_AVAILABLE_LOCALES": "en, pt_BR"}))
	if !slices.Equal(l.Available, []string{"en", "pt_BR"}) || l.Fallback != "en" {
		t.Errorf("locales = %+v", l)
	}
	l = faq.LocalesFromEnv(config.NewEnv(map[string]string{"APP_LOCALE": "pt_BR", "APP_FALLBACK_LOCALE": "pt_BR"}))
	if !slices.Equal(l.Available, []string{"pt_BR"}) || l.Fallback != "pt_BR" {
		t.Errorf("locales = %+v", l)
	}
}

func TestRegistersTheLocales(t *testing.T) {
	l := faq.From(newApp(t).Context()).Locales()
	if !slices.Equal(l.Available, []string{"en", "pt_BR"}) || l.Fallback != "en" {
		t.Errorf("locales = %+v", l)
	}
}

func TestStoresAndRetrievesTranslationsPerLocale(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	created := create(t, client, faq.Faq{
		Question: faq.Translations{"en": "How do I reset my password?", "pt_BR": "Como redefino minha senha?"},
		Answer:   faq.Translations{"en": `Click "forgot password".`, "pt_BR": `Clique em "esqueci minha senha".`},
	})
	f, err := model.Find[faq.Faq](ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if f.Question.Get("en") != "How do I reset my password?" || f.Question.Get("pt_BR") != "Como redefino minha senha?" {
		t.Errorf("question = %v", f.Question)
	}
	if f.Answer.Translate(ctx, "pt_BR") != `Clique em "esqueci minha senha".` {
		t.Errorf("answer = %v", f.Answer)
	}
	if f.IsActive == nil || !*f.IsActive {
		t.Error("active by default")
	}
}

func TestFallsBackToTheFallbackLocale(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	c := create(t, client, faq.FaqCategory{Name: faq.Translations{"en": "Billing"}, Slug: "billing"})
	c, _ = model.Find[faq.FaqCategory](ctx, c.ID)
	if c.Name.Get("pt_BR") != "" || c.Name.Translate(ctx, "pt_BR") != "Billing" {
		t.Errorf("name = %v", c.Name)
	}
}

func TestFaqsBelongToAnOptionalCategory(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	c := create(t, client, faq.FaqCategory{Name: faq.Translations{"en": "Billing"}, Slug: "billing"})
	loose := create(t, client, faq.Faq{Question: faq.Translations{}, Answer: faq.Translations{}})
	if got, err := loose.Category(ctx); got != nil || err != nil {
		t.Errorf("category = %v, %v", got, err)
	}
	for range 3 {
		create(t, client, faq.Faq{FaqCategoryID: &c.ID, Question: faq.Translations{}, Answer: faq.Translations{}})
	}
	faqs, err := c.Faqs(ctx)
	if err != nil || len(faqs) != 3 {
		t.Fatalf("faqs = %d, %v", len(faqs), err)
	}
	if got, err := faqs[0].Category(ctx); err != nil || got == nil || got.ID != c.ID {
		t.Errorf("category = %v, %v", got, err)
	}
}

func TestDeletingACategoryKeepsItsFaqs(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	c := create(t, client, faq.FaqCategory{Name: faq.Translations{"en": "Billing"}, Slug: "billing"})
	f := create(t, client, faq.Faq{FaqCategoryID: &c.ID, Question: faq.Translations{}, Answer: faq.Translations{}})
	if _, err := model.Query[faq.FaqCategory]().WhereEq("id", c.ID).Delete(ctx); err != nil {
		t.Fatal(err)
	}
	if f, err := model.Find[faq.Faq](ctx, f.ID); err != nil || f.FaqCategoryID != nil {
		t.Errorf("faq = %+v, %v", f, err)
	}
}

func TestScopesActiveAndOrdered(t *testing.T) {
	client := newApp(t)
	ctx := client.Context()
	second := create(t, client, faq.Faq{Order: 2, Question: faq.Translations{}, Answer: faq.Translations{}})
	first := create(t, client, faq.Faq{Order: 1, Question: faq.Translations{}, Answer: faq.Translations{}})
	create(t, client, faq.Faq{IsActive: new(false), Question: faq.Translations{}, Answer: faq.Translations{}})

	if n, err := model.Query[faq.Faq]().Scope(faq.Active).Count(ctx); err != nil || n != 2 {
		t.Errorf("active = %d, %v", n, err)
	}
	faqs, err := model.Query[faq.Faq]().Scope(faq.Active).Scope(faq.Ordered).Get(ctx)
	if got := ids(faqs, func(f faq.Faq) int64 { return f.ID }); err != nil || !slices.Equal(got, []int64{first.ID, second.ID}) {
		t.Errorf("active ordered = %v, %v", got, err)
	}

	b := create(t, client, faq.FaqCategory{Name: faq.Translations{}, Slug: "b", Order: 2})
	a := create(t, client, faq.FaqCategory{Name: faq.Translations{}, Slug: "a", Order: 1})
	create(t, client, faq.FaqCategory{Name: faq.Translations{}, Slug: "hidden", IsActive: new(false)})
	cats, err := model.Query[faq.FaqCategory]().Scope(faq.Active).Scope(faq.Ordered).Get(ctx)
	if got := ids(cats, func(c faq.FaqCategory) int64 { return c.ID }); err != nil || !slices.Equal(got, []int64{a.ID, b.ID}) {
		t.Errorf("categories = %v, %v", got, err)
	}
	if c, err := faq.CategoryBySlug(ctx, "a"); err != nil || c == nil || c.ID != a.ID {
		t.Errorf("by slug = %v, %v", c, err)
	}
	if c, err := faq.CategoryBySlug(ctx, "nope"); err != nil || c != nil {
		t.Errorf("missing slug = %v, %v", c, err)
	}
}
