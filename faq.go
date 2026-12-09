// Package faq stores translatable FAQs for Laravel for Go: categories (faq_categories) and
// questions/answers (faqs). The translatable columns are JSON locale maps (Translations), the
// same storage as the PHP package with spatie/laravel-translatable.
package faq

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

// FaqCategory groups FAQs. PHP routes it by Slug: see CategoryBySlug.
type FaqCategory struct {
	ID       int64        `json:"id"`
	Name     Translations `json:"name"`
	Slug     string       `json:"slug"`
	Order    int64        `json:"order" db:",default"`
	IsActive *bool        `json:"is_active" db:",default"` // nil on create = true
	// Timestamps.
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (FaqCategory) TableName() string { return "faq_categories" }

// Faq is a question and its answer, optionally in a category.
type Faq struct {
	ID            int64        `json:"id"`
	FaqCategoryID *int64       `json:"faq_category_id"`
	Question      Translations `json:"question"`
	Answer        Translations `json:"answer"`
	Order         int64        `json:"order" db:",default"`
	IsActive      *bool        `json:"is_active" db:",default"` // nil on create = true
	// Timestamps.
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Faq) TableName() string { return "faqs" }

// Active is the is_active = true scope: model.Query[faq.Faq]().Scope(faq.Active).
func Active[T any](q *model.Builder[T]) *model.Builder[T] { return q.WhereEq("is_active", true) }

// Ordered orders by the order column: .Scope(faq.Active).Scope(faq.Ordered).
func Ordered[T any](q *model.Builder[T]) *model.Builder[T] { return q.OrderBy("order") }

// Category returns the FAQ's category, nil without one.
func (f *Faq) Category(ctx context.Context) (*FaqCategory, error) {
	if f.FaqCategoryID == nil {
		return nil, nil
	}
	c, err := model.Find[FaqCategory](ctx, *f.FaqCategoryID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &c, err
}

// Faqs returns the category's FAQs.
func (c *FaqCategory) Faqs(ctx context.Context) ([]Faq, error) {
	return model.Query[Faq]().WhereEq("faq_category_id", c.ID).Get(ctx)
}

// CategoryBySlug returns the category with slug (the PHP route key), nil when none.
func CategoryBySlug(ctx context.Context, slug string) (*FaqCategory, error) {
	c, err := model.Query[FaqCategory]().WhereEq("slug", slug).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &c, err
}

// Package registers the migration and the locales.
type Package struct {
	configure []func(*Locales)
	locales   Locales
}

// New returns the package; configure runs after the env is read.
func New(configure ...func(*Locales)) *Package { return &Package{configure: configure} }

// Register reads the locales from the env and adds the migration.
func (p *Package) Register(app *laravel.Registrar) error {
	locales := LocalesFromEnv(app.Env())
	for _, c := range p.configure {
		c(&locales)
	}
	p.locales = locales
	app.Services(p)
	app.Migrations(Migrations...)
	return nil
}

// Locales returns the configured locales.
func (p *Package) Locales() Locales { return p.locales }

// From returns the registered package.
func From(ctx context.Context) *Package { return laravel.ServicesOf[*Package](ctx) }

// Migrations creates faq_categories and faqs; Register adds them.
var Migrations = []db.Migration{{Name: "2026_12_09_000000_create_faq_tables", Run: createTables}}

func createTables(ctx context.Context) error {
	if err := schema.Create(ctx, "faq_categories", func(t *schema.Blueprint) {
		t.ID()
		t.JSON("name")
		t.String("slug").Unique()
		t.Integer("order").Unsigned().Default(0)
		t.Boolean("is_active").Default(true).Index()
		t.Timestamps()
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "faqs", func(t *schema.Blueprint) {
		t.ID()
		t.ForeignID("faq_category_id").Nullable().References("faq_categories").NullOnDelete()
		t.JSON("question")
		t.JSON("answer")
		t.Integer("order").Unsigned().Default(0)
		t.Boolean("is_active").Default(true).Index()
		t.Timestamps()
	})
}
