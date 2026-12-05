package diff

import (
	"context"
	_ "embed"
	"net/http"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/diff/gen"
	"github.com/ZhijieGears/diff/ops"
)

//go:embed gear.yaml
var Manifest []byte

type Gear struct{}

var _ gen.Handler = (*Gear)(nil)

func New() *Gear { return &Gear{} }

func (g *Gear) DiffText(_ context.Context, req *gen.TextDiffRequest) (*gen.TextDiffResult, error) {
	r := ops.DiffText(ops.TextOptions{
		Granularity: req.Granularity.Or(gen.TextDiffRequestGranularityChar),
		Whitespace:  req.Whitespace.Or(gen.TextDiffRequestWhitespaceExact),
		IgnoreCase:  req.IgnoreCase.Or(false),
		IgnoreWidth: req.IgnoreWidth.Or(false),
	}, req.Old, req.New)
	return &r, nil
}

func (g *Gear) NewError(ctx context.Context, err error) *gen.ProblemStatusCode {
	p := gearkit.ProblemFor(ctx, err)
	return &gen.ProblemStatusCode{StatusCode: p.Status, Response: gen.Problem{
		Type: "about:blank", Status: p.Status, Code: p.Code, Retryable: p.Retryable,
		Detail: gen.NewOptString(p.Detail),
	}}
}

func Handler(g *Gear) (http.Handler, error) {
	return gen.NewServer(g,
		gen.WithErrorHandler(gearkit.ErrorHandler),
		gen.WithNotFound(gearkit.NotFound),
		gen.WithMethodNotAllowed(gearkit.MethodNotAllowed),
	)
}
