package view

import (
	"context"
	"io"

	"github.com/a-h/templ"
	m "github.com/sj14/htmlements"
)

// Only the remaining templ pages pass children through the context.
func templSlot(build func(context.Context, m.Component) m.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		child := templ.GetChildren(ctx)
		ctx = templ.ClearChildren(ctx)
		return build(ctx, child).Render(ctx, w)
	})
}

func layout(title, user string) templ.Component {
	return templSlot(func(ctx context.Context, child m.Component) m.Component {
		return pageLayout(ctx, title, user, child)
	})
}

func panel(classes string) templ.Component {
	return templSlot(func(_ context.Context, child m.Component) m.Component {
		return panelSection(classes).With(child)
	})
}

func checkbox(id, name, value string, checked bool) templ.Component {
	return templSlot(func(_ context.Context, child m.Component) m.Component {
		return checkboxLabel(id, name, value, checked, child)
	})
}
