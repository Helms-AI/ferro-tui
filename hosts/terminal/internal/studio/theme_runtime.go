package studio

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/tetratelabs/wazero"
)

// Helms-AI/ferro-theme v0.5.0, verified against the release SHA256SUMS.txt.
//
//go:embed theme.wasm
var themeModule []byte

const themeModuleSHA256 = "6b20b335369b7f7365f55ced8547ac6a2da7933b0e8b02bdc334ad6b16fe5fac"

type themeRuntime struct {
	runtime  wazero.Runtime
	compiled wazero.CompiledModule
}

func openThemeRuntime() (*themeRuntime, error) {
	if fmt.Sprintf("%x", sha256.Sum256(themeModule)) != themeModuleSHA256 {
		return nil, errors.New("embedded Ferro theme engine checksum mismatch")
	}
	ctx := context.Background()
	config := wazero.NewRuntimeConfig().WithMemoryLimitPages(1024).WithCloseOnContextDone(true)
	r := wazero.NewRuntimeWithConfig(ctx, config)
	m, err := r.CompileModule(ctx, themeModule)
	if err != nil {
		r.Close(ctx)
		return nil, err
	}
	if len(m.ImportedFunctions()) != 0 || len(m.ImportedMemories()) != 0 ||
		m.ExportedFunctions()["resolve_theme_snapshot_json"] == nil || m.ExportedFunctions()["ferro_wasm_is_trapped"] == nil || m.ExportedMemories()["memory"] == nil {
		r.Close(ctx)
		return nil, errors.New("invalid Ferro theme engine exports or imports")
	}
	return &themeRuntime{r, m}, nil
}

func (r *themeRuntime) close() { r.runtime.Close(context.Background()) }

func wasmFlag(b bool) uint64 {
	if b {
		return 1
	}
	return 0
}

// Compile once, instantiate for each distinct request. No filesystem, WASI,
// environment or network imports are supplied to the guest.
func (r *themeRuntime) resolve(in snapshotInput) (palette, bool) {
	// The engine reports revision zero for built-ins, which have no file.
	if len(in.Source) == 0 {
		in.ContentRevision = 0
	}
	prefs, err := json.Marshal(in.Appearance)
	if err != nil || len(prefs) > 16384 || len(in.Source) > packageLimit {
		return palette{}, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	m, err := r.runtime.InstantiateModule(ctx, r.compiled, wazero.NewModuleConfig().WithName("").WithStartFunctions())
	if err != nil {
		return palette{}, false
	}
	defer m.Close(context.Background())
	mem := m.Memory()
	const page = 65536
	const descriptor = 24
	pages, ok := mem.Grow(uint32((descriptor + len(prefs) + len(in.Source) + page - 1) / page))
	if !ok {
		return palette{}, false
	}
	out := pages * page
	p := out + descriptor
	q := p + uint32(len(prefs))
	if !mem.Write(p, prefs) || !mem.Write(q, in.Source) {
		return palette{}, false
	}
	// Ferro strings are a wasm32 pointer with u64 length and capacity.
	n, k := uint64(len(prefs)), uint64(len(in.Source))
	_, err = m.ExportedFunction("resolve_theme_snapshot_json").Call(ctx,
		uint64(out), uint64(p), n, n, uint64(q), k, k,
		wasmFlag(in.System.Dark), wasmFlag(in.System.HighContrast), wasmFlag(in.System.ReducedMotion), in.ContentRevision)
	if err != nil {
		return palette{}, false
	}
	trap, err := m.ExportedFunction("ferro_wasm_is_trapped").Call(ctx)
	if err != nil || len(trap) != 1 || trap[0] != 0 {
		return palette{}, false
	}
	ptr, ok := mem.ReadUint32Le(out)
	size, valid := mem.ReadUint64Le(out + 8)
	if !ok || !valid || size == 0 || size >= 16384 {
		return palette{}, false
	}
	raw, ok := mem.Read(ptr, uint32(size))
	if !ok {
		return palette{}, false
	}
	return decodeSnapshot(in, raw)
}
