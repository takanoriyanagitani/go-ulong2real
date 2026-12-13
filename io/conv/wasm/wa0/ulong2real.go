package ulong2real4wa0

import (
	"context"
	"errors"

	u2r "github.com/takanoriyanagitani/go-ulong2real"
	"github.com/tetratelabs/wazero"
	wa "github.com/tetratelabs/wazero/api"
)

var (
	ErrInvalidResultSize error = errors.New("invalid result size")
	ErrInvalidInstance   error = errors.New("invalid instance")
	ErrWrite             error = errors.New("unable to write the page")
	ErrRead              error = errors.New("unable to read the half page")
)

type WasmRuntime struct{ wazero.Runtime }

func (r WasmRuntime) Close(ctx context.Context) error {
	return r.Runtime.Close(ctx) //nolint:wrapcheck
}

func (r WasmRuntime) Compile(
	wasm []byte,
) func(context.Context) (WasmModule, error) {
	return func(ctx context.Context) (WasmModule, error) {
		compiled, err := r.Runtime.CompileModule(ctx, wasm)
		return WasmModule{CompiledModule: compiled}, err //nolint:wrapcheck
	}
}

func (r WasmRuntime) Instantiate(
	cfg wazero.ModuleConfig,
) func(WasmModule) func(context.Context) (WasmInstance, error) {
	return func(mdl WasmModule) func(context.Context) (WasmInstance, error) {
		return func(ctx context.Context) (WasmInstance, error) {
			amod, err := r.Runtime.InstantiateModule(
				ctx,
				mdl.CompiledModule,
				cfg,
			)
			return WasmInstance{Module: amod}, err //nolint:wrapcheck
		}
	}
}

func (r WasmRuntime) InstantiateDefault() func(WasmModule) func(context.Context) (WasmInstance, error) {
	return r.Instantiate(wazero.NewModuleConfig())
}

type WasmModule struct{ wazero.CompiledModule }

type WasmInstance struct{ wa.Module }

func (i WasmInstance) Memory() wa.Memory { return i.Module.Memory() }

func (i WasmInstance) GetFuncByName(name string) wa.Function {
	return i.Module.ExportedFunction(name)
}

func (i WasmInstance) CopyToWasm(data []byte, offset uint32) error {
	ok := i.Memory().Write(offset, data)
	if ok {
		return nil
	}

	return ErrWrite
}

func (i WasmInstance) CopyToHost(offset, bytecount uint32, buf []byte) error {
	view, ok := i.Memory().Read(offset, bytecount)
	if !ok {
		return ErrRead
	}

	copy(buf, view)

	return nil
}

func (i WasmInstance) LoadPage(buf *u2r.InOut, offset uint32) error {
	var page []byte = buf.In[:]
	return i.CopyToWasm(page, offset)
}

func (i WasmInstance) GetHalf(buf *u2r.InOut, offset uint32) error {
	return i.CopyToHost(offset, 32768, buf.Out[:])
}

type WasmFunc struct{ wa.Function }

func (f WasmFunc) VoidToDword(ctx context.Context) (uint32, error) {
	results, err := f.Function.Call(ctx)
	if nil != err {
		return 0, err //nolint:wrapcheck
	}
	if 1 != len(results) {
		return 0, ErrInvalidResultSize
	}

	var r0 uint64 = results[0]
	return uint32(r0), nil //nolint:gosec
}

func (f WasmFunc) VoidToVoid(ctx context.Context) (struct{}, error) {
	results, err := f.Function.Call(ctx)
	if nil != err {
		return struct{}{}, err //nolint:wrapcheck
	}
	if 0 != len(results) {
		return struct{}{}, ErrInvalidResultSize
	}

	return struct{}{}, nil
}

type Converter struct {
	WasmInstance

	GetReadOffset  WasmFunc
	GetWriteOffset WasmFunc
	Convert        WasmFunc
}

func (c Converter) ReadOffset(ctx context.Context) (uint32, error) {
	return c.GetReadOffset.VoidToDword(ctx)
}

func (c Converter) WriteOffset(ctx context.Context) (uint32, error) {
	return c.GetWriteOffset.VoidToDword(ctx)
}

func (c Converter) UlongToReal(ctx context.Context) (struct{}, error) {
	return c.Convert.VoidToVoid(ctx)
}

func (c Converter) Process(
	buf *u2r.InOut,
) func(context.Context) (struct{}, error) {
	return func(ctx context.Context) (struct{}, error) {
		roff, rerr := c.ReadOffset(ctx)
		if nil != rerr {
			return struct{}{}, rerr
		}

		woff, werr := c.WriteOffset(ctx)
		if nil != werr {
			return struct{}{}, werr
		}

		lerr := c.WasmInstance.LoadPage(buf, roff)
		if nil != lerr {
			return struct{}{}, lerr
		}

		_, cerr := c.UlongToReal(ctx)
		if nil != cerr {
			return struct{}{}, cerr
		}

		gerr := c.WasmInstance.GetHalf(buf, woff)

		return struct{}{}, gerr
	}
}

func (c Converter) AsConverter() u2r.Converter { return c.Process }

type WasmConfig struct {
	GetReadOffsetName  string
	GetWriteOffsetName string
	ConvertName        string
}

func (c WasmConfig) InstanceToConverter(mdl WasmInstance) (Converter, error) {
	var ret Converter

	var rfun wa.Function = mdl.GetFuncByName(c.GetReadOffsetName)
	var wfun wa.Function = mdl.GetFuncByName(c.GetWriteOffsetName)
	var cfun wa.Function = mdl.GetFuncByName(c.ConvertName)

	var rng bool = nil == rfun
	var wng bool = nil == wfun
	var cng bool = nil == cfun

	var ng bool = rng || wng || cng
	if ng {
		return ret, ErrInvalidInstance
	}

	return Converter{
		WasmInstance:   mdl,
		GetReadOffset:  WasmFunc{Function: rfun},
		GetWriteOffset: WasmFunc{Function: wfun},
		Convert:        WasmFunc{Function: cfun},
	}, nil
}

//nolint:gochecknoglobals
var WasmConfigDefault WasmConfig = WasmConfig{
	GetReadOffsetName:  "offset4read",
	GetWriteOffsetName: "offset4write",
	ConvertName:        "convert",
}
