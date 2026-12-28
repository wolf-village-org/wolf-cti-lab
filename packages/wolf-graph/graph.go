package graph

import (
	"context"
	_ "embed"
	"encoding/binary"
	"fmt"
	"github.com/tetratelabs/wazero"
	"image"
	"math"
)

//go:embed wolf.wasm
var WASM []byte

type Node struct {
	ID, Label, Kind string
	X, Y            uint32
}
type Edge struct{ From, To, Type string }
type Graph struct {
	Nodes []Node
	Edges []Edge
}

// Stable ring positions depend only on the order in the snapshot.
func (g *Graph) Layout() {
	for i := range g.Nodes {
		r := math.Sqrt((float64(i) + 1) / float64(len(g.Nodes)))
		a := float64(i) * 2.399963229728653
		g.Nodes[i].X = uint32(512 + 480*r*math.Cos(a))
		g.Nodes[i].Y = uint32(288 + 264*r*math.Sin(a))
	}
}

type Engine struct {
	rt   wazero.Runtime
	mod  wazero.CompiledModule
	slot chan struct{}
}

func New(ctx context.Context) (*Engine, error) {
	rt := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithMemoryLimitPages(128).WithCloseOnContextDone(true))
	mod, err := rt.CompileModule(ctx, WASM)
	if err != nil {
		rt.Close(ctx)
		return nil, err
	}
	return &Engine{rt, mod, make(chan struct{}, 1)}, nil
}
func (e *Engine) Close() { e.rt.Close(context.Background()) }
func (e *Engine) Render(ctx context.Context, g Graph) (*image.RGBA, error) {
	if len(g.Nodes) > 10000 || len(g.Edges) > 50000 {
		return nil, fmt.Errorf("oversize graph")
	}
	select {
	case e.slot <- struct{}{}:
		defer func() { <-e.slot }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	m, err := e.rt.InstantiateModule(ctx, e.mod, wazero.NewModuleConfig().WithName(""))
	if err != nil {
		return nil, err
	}
	defer m.Close(ctx)
	mem := m.Memory()
	p, ok := mem.Grow(48)
	if !ok {
		return nil, fmt.Errorf("memory growth failed")
	}
	const size = 1024 * 576
	base := p * 65536
	data := make([]byte, 0, 8*(len(g.Nodes)+len(g.Edges)))
	pair := func(a, b uint32) {
		data = binary.LittleEndian.AppendUint32(data, a)
		data = binary.LittleEndian.AppendUint32(data, b)
	}
	ids := map[string]uint32{}
	for i, n := range g.Nodes {
		if n.X < 3 || n.X > 1020 || n.Y < 3 || n.Y > 572 {
			return nil, fmt.Errorf("outside canvas")
		}
		ids[n.ID] = uint32(i)
		pair(n.X, n.Y)
	}
	for _, l := range g.Edges {
		a, u := ids[l.From]
		b, v := ids[l.To]
		if !u || !v {
			return nil, fmt.Errorf("bad edge")
		}
		pair(a, b)
	}
	if !mem.Write(base+size*4, data) {
		return nil, fmt.Errorf("memory write failed")
	}
	_, err = m.ExportedFunction("draw").Call(ctx, uint64(base), size, uint64(base+size*4), uint64(len(data)/4), uint64(len(g.Nodes)), 0)
	if err != nil {
		return nil, err
	}
	buf, ok := mem.Read(base, size*4)
	if !ok {
		return nil, fmt.Errorf("memory read failed")
	}
	img := image.NewRGBA(image.Rect(0, 0, 1024, 576))
	copy(img.Pix, buf)
	return img, nil
}
