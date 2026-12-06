package diff

import (
	"context"
	_ "embed"
	"errors"
	"net/http"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/diff/v2/gen"
	"github.com/ZhijieGears/diff/v2/ops"
)

//go:embed gear.yaml
var Manifest []byte

type Gear struct{}

var _ gen.Handler = (*Gear)(nil)

// New builds the Gear on the data installed in dataDir. Everything it builds from code or data is a load unit
// registered in the returned Units (launchpad docs/platform/performance.md section 2): data packages, raw files
// and the models of c.Models through Units.Data, the rest through gearkit.Unit; nothing is built at package
// initialization.
func New(dataDir string, c gearkit.Config) (*Gear, *gearkit.Units, error) {
	units := gearkit.NewUnits(c)
	if _, err := units.Data(dataDir, Manifest); err != nil {
		return nil, nil, err
	}
	g := &Gear{}
	if err := units.Start(); err != nil {
		return nil, nil, err
	}
	return g, units, nil
}

func Open(dataDir string, c gearkit.Config) (http.Handler, error) {
	g, _, err := New(dataDir, c)
	if err != nil {
		return nil, err
	}
	return Handler(g)
}

func (g *Gear) DiffText(_ context.Context, req *gen.TextDiffRequest) (*gen.TextDiffResult, error) {
	r := ops.DiffText(ops.TextOptions{
		Granularity: req.Granularity.Or(gen.TextDiffRequestGranularityChar),
		Whitespace:  req.Whitespace.Or(gen.TextDiffRequestWhitespaceExact),
		IgnoreCase:  req.IgnoreCase.Or(false),
		IgnoreWidth: req.IgnoreWidth.Or(false),
	}, req.Old, req.New)
	return &r, nil
}

func (g *Gear) DiffJson(_ context.Context, req *gen.JsonDiffRequest) (*gen.JsonDiffResult, error) {
	merge := req.Format.Or(gen.JsonDiffRequestFormatJSONPatch) == gen.JsonDiffRequestFormatMergePatch
	r, err := ops.DiffJSON(req.Old, req.New, merge)
	if err != nil {
		return nil, err
	}
	out := &gen.JsonDiffResult{Patch: r.Patch}
	if r.Problem != "" {
		out.Problem = gen.NewOptString(r.Problem)
	}
	return out, nil
}

func (g *Gear) ApplyJsonPatch(_ context.Context, req *gen.JsonPatchRequest) (*gen.JsonPatchResult, error) {
	operations := make([][]byte, len(req.Patch))
	for i, p := range req.Patch {
		operations[i] = p
	}
	r, err := ops.ApplyJSONPatch(req.Document, operations)
	if err != nil {
		return nil, err
	}
	if r.Problem != "" {
		return &gen.JsonPatchResult{Ok: false, Index: gen.NewOptInt(r.Index), Problem: gen.NewOptString(r.Problem)}, nil
	}
	return &gen.JsonPatchResult{Ok: true, Document: r.Document}, nil
}

func (g *Gear) ApplyMergePatch(_ context.Context, req *gen.MergePatchRequest) (*gen.MergePatchResult, error) {
	d, err := ops.ApplyMergePatch(req.Document, req.Patch)
	if err != nil {
		return nil, err
	}
	return &gen.MergePatchResult{Document: d}, nil
}

func (g *Gear) DiffXml(_ context.Context, req *gen.XmlDiffRequest) (*gen.XmlDiffResult, error) {
	ignore := req.Whitespace.Or(gen.XmlDiffRequestWhitespaceExact) == gen.XmlDiffRequestWhitespaceIgnore
	r := ops.DiffXML(req.Old, req.New, ignore)
	if r.Problem != "" {
		return &gen.XmlDiffResult{Problem: gen.NewOptString(r.Problem)}, nil
	}
	return &gen.XmlDiffResult{Patch: gen.NewOptString(r.Patch)}, nil
}

func (g *Gear) ApplyXmlPatch(_ context.Context, req *gen.XmlPatchRequest) (*gen.XmlPatchResult, error) {
	r := ops.ApplyXMLPatch(req.Document, req.Patch)
	if r.Problem == "" {
		return &gen.XmlPatchResult{Ok: true, Document: gen.NewOptString(r.Document)}, nil
	}
	out := &gen.XmlPatchResult{Problem: gen.NewOptString(r.Problem)}
	if r.Index >= 0 {
		out.Index = gen.NewOptInt(r.Index)
	}
	return out, nil
}

func (g *Gear) NewError(ctx context.Context, err error) *gen.ProblemStatusCode {
	p := gearkit.ProblemFor(ctx, err)
	return &gen.ProblemStatusCode{StatusCode: p.Status, Response: gen.Problem{
		Type: "about:blank", Status: p.Status, Code: p.Code, Retryable: p.Retryable,
		Detail: gen.NewOptString(p.Detail),
	}}
}

func Handler(g *Gear) (http.Handler, error) {
	srv, err := gen.NewServer(g,
		gen.WithErrorHandler(gearkit.ErrorHandler),
		gen.WithNotFound(gearkit.NotFound),
		gen.WithMethodNotAllowed(gearkit.MethodNotAllowed),
	)
	if err != nil {
		return nil, err
	}
	// ogen v1.27.0 generates no router, so no ServeHTTP, for a contract without operations.
	h, ok := any(srv).(http.Handler)
	if !ok {
		return nil, errors.New("contract/openapi.yaml has no operations yet")
	}
	return h, nil
}
