package dashboard

import (
	"github.com/xmhrnx/giode"

	"github.com/xmhrnx/serverus/internal/domain"
	"github.com/xmhrnx/serverus/internal/ui/theme"
	"github.com/xmhrnx/serverus/internal/ui/widgets"
)

var sizes = []struct {
	size  domain.CardSize
	label string
	name  string
}{
	{domain.CardSmall, "S", "Small"},
	{domain.CardMedium, "M", "Half width"},
	{domain.CardLarge, "L", "Full width"},
	{domain.CardFill, "F", "Fill the rest of the row"},
}

// cardKind is the payload of a dragged card.
type cardKind string

// controls are one card's edit actions: width and remove, and the drag
// that moves it.
type controls struct {
	kind   string
	drop   *widgets.ToolButton
	sizes  []*giode.PressableElement
	drag   *giode.DraggableElement
	target *giode.DropTargetElement
	// frame is the card in its edit frame, drawn by drag this frame.
	frame giode.Element
}

func (b *Board) controlsFor(kind string) *controls {
	return b.controls.Get(kind, func() *controls {
		c := &controls{kind: kind}
		c.drop = widgets.NewToolButton("x", "Remove the card", func() { b.remove(kind) }).Tint(theme.Danger)
		for _, s := range sizes {
			s := s
			c.sizes = append(c.sizes, giode.Pressable(func(ps giode.PressState) giode.Element {
				bg, fg := giode.Color("transparent"), theme.Muted
				switch {
				case b.sizeOf(kind) == s.size:
					bg, fg = theme.SelectedFill, theme.Primary
				case ps.Hovered:
					bg = theme.HoverFill
				}
				return giode.Box(giode.Styles{Width: 24, Height: 24, BorderRadius: theme.RadiusSm, Background: bg, Align: giode.AlignCenter, Justify: giode.JustifyCenter},
					giode.Text(s.label, giode.Styles{Color: fg, FontSize: theme.TextXS, FontWeight: giode.FontWeightBold}))
			}).Label(s.name).OnClick(func(giode.ClickEvent) { b.resize(kind, s.size) }))
		}
		c.drag = giode.Draggable(cardKind(kind), func(giode.DragState) giode.Element { return c.frame }).
			Label("Move the card").
			OnDragStart(func() { b.dragging = kind }).
			OnDragEnd(func(giode.DragResult) { b.dragging = "" })
		c.target = giode.DropTarget(func(s giode.DropState) giode.Element { return b.dropMark(kind, s, c.drag) }).
			Accept(giode.DragAccept[cardKind]()).
			OnDrop(func(e giode.DropEvent) {
				if from, ok := giode.DragPayload[cardKind](e.Payload); ok {
					b.moveTo(string(from), kind)
				}
			})
		return c
	})
}

// dropMark draws the card, with a bar on the side the dragged card
// lands on while it's held over this one.
func (b *Board) dropMark(kind string, s giode.DropState, card giode.Element) giode.Element {
	if !s.Over || b.dragging == "" || b.dragging == kind {
		return card
	}
	bar := giode.Box(giode.Styles{Width: 4, Height: -1, BorderRadius: 2, Background: theme.Primary})
	box := giode.Box(giode.Styles{FlexGrow: 1, Width: -1, FlexDirection: giode.FlexDirectionColumn}, card)
	row := giode.Styles{Width: -1, FlexGrow: 1, Gap: theme.Space2, Wrap: giode.WrapNoWrap, Align: giode.AlignStretch}
	if b.index(b.dragging) > b.index(kind) {
		return giode.Row(row, bar, box) // lands before this card
	}
	return giode.Row(row, box, bar) // lands after it
}

func (b *Board) sizeOf(kind string) domain.CardSize {
	for _, c := range b.Cards() {
		if c.Kind == kind {
			return c.Size
		}
	}
	return ""
}

// editFrame wraps a card while editing: a grip, its width choices and
// remove above it, inside a highlighted outline, and makes it draggable
// onto the other cards.
func (b *Board) editFrame(spec Spec, card giode.Element) giode.Element {
	c := b.controlsFor(spec.Kind)
	sizeButtons := make([]giode.Element, len(c.sizes))
	for i, s := range c.sizes {
		sizeButtons[i] = s
	}
	// The card shows its own title; the bar keeps to a grip and its
	// icon so the actions fit on a small card.
	bar := giode.Row(giode.Styles{Width: -1, Gap: 2, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
		giode.Row(giode.Styles{FlexGrow: 1, Gap: 6, Align: giode.AlignCenter, Padding: giode.Inset{Left: 4}},
			theme.Icon("grip-vertical", 14, theme.Muted), theme.Icon(spec.Icon, 14, theme.Muted)),
		giode.Row(giode.Styles{Gap: 2, Padding: giode.UniformInset(2), Background: theme.Sunken, BorderRadius: theme.RadiusMd}, sizeButtons...),
		c.drop,
	)
	c.frame = giode.Box(giode.Styles{
		Width: -1, FlexGrow: 1, FlexDirection: giode.FlexDirectionColumn, Gap: theme.Space2,
		Padding: giode.UniformInset(theme.Space2), BorderRadius: theme.RadiusLg + 4,
		BorderWidth: 1, BorderColor: theme.Primary, Background: theme.Tint(theme.Primary, 0.06),
	}, bar, card)
	return c.target
}

// unavailable stands in for a card with nothing to show here.
func unavailable(spec Spec) giode.Element {
	return widgets.Card(giode.Styles{Width: -1, FlexGrow: 1, Align: giode.AlignCenter, Justify: giode.JustifyCenter},
		theme.Icon(spec.Icon, 20, theme.Faint),
		giode.Text(spec.Title, theme.Heading),
		giode.Text("Nothing to show on this server", theme.Caption),
	)
}
