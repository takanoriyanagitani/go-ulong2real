package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"os"
	"strconv"

	u2r "github.com/takanoriyanagitani/go-ulong2real"
	w2 "github.com/takanoriyanagitani/go-ulong2real/io/conv/wasm/wa0"
	"github.com/tetratelabs/wazero"
)

//nolint:gochecknoglobals
var rcfg wazero.RuntimeConfig = wazero.NewRuntimeConfig()

//nolint:gochecknoglobals
var ioRuntime func(context.Context) (w2.WasmRuntime, error) = func(
	ctx context.Context,
) (w2.WasmRuntime, error) {
	var rtm wazero.Runtime = wazero.NewRuntimeWithConfig(
		ctx,
		rcfg,
	)
	return w2.WasmRuntime{Runtime: rtm}, nil
}

func ioEnvValByKey(key string) func(context.Context) (string, error) {
	return func(_ context.Context) (string, error) {
		return os.Getenv(key), nil
	}
}

//nolint:gochecknoglobals
var ioWasmFilename func(context.Context) (string, error) = ioEnvValByKey(
	"ENV_WASM_PATH",
)

//nolint:gochecknoglobals
var string2int func(string) (int, error) = strconv.Atoi

func ioBind[T, U any](
	impure func(context.Context) (T, error),
	pure func(T) (U, error),
) func(context.Context) (U, error) {
	return func(ctx context.Context) (u U, err error) {
		t, err := impure(ctx)
		if nil != err {
			return u, err
		}

		return pure(t)
	}
}

func parseSizeLimit(slmt string) (int, error) {
	val, err := string2int(slmt)
	if nil == err {
		return val, nil
	}

	slog.Warn(
		"invalid size limit got",
		"rejected", slmt,
		"key", "ENV_WASM_SIZE_LIMIT",
	)

	return 0, err
}

//nolint:gochecknoglobals
var ioWasmSizeLimit func(context.Context) (int, error) = ioBind(
	ioEnvValByKey("ENV_WASM_SIZE_LIMIT"),
	parseSizeLimit,
)

func limit2reader2bytes(limit int) func(io.Reader) ([]byte, error) {
	return func(rdr io.Reader) ([]byte, error) {
		lmtd := &io.LimitedReader{R: rdr, N: int64(limit)}
		var buf bytes.Buffer
		_, err := io.Copy(&buf, lmtd)
		return buf.Bytes(), err
	}
}

func filename2bytes(
	limit int,
) func(string) func(context.Context) ([]byte, error) {
	var rdr2bytes func(io.Reader) ([]byte, error) = limit2reader2bytes(limit)
	return func(fname string) func(context.Context) ([]byte, error) {
		return func(ctx context.Context) ([]byte, error) {
			file, err := os.Open(fname) //nolint:gosec
			if nil != err {
				return nil, err //nolint:wrapcheck
			}
			defer file.Close() //nolint:errcheck

			return rdr2bytes(file)
		}
	}
}

//nolint:gochecknoglobals
var ioWasmBytes func(context.Context) ([]byte, error) = func(
	ctx context.Context,
) ([]byte, error) {
	lmt, err := ioWasmSizeLimit(ctx)
	if nil != err {
		return nil, err
	}

	wname, err := ioWasmFilename(ctx)
	if nil != err {
		return nil, err
	}

	dat, err := filename2bytes(lmt)(wname)(ctx)
	if nil != err {
		slog.Warn(
			"unable to get wasm bytes",
			"filename", wname,
			"key", "ENV_WASM_PATH",
		)
	}
	return dat, err
}

//nolint:gochecknoglobals
var ioConfig func(context.Context) (w2.WasmConfig, error) = func(
	_ context.Context,
) (w2.WasmConfig, error) {
	return w2.WasmConfigDefault, nil
}

func sub(ctx context.Context) (struct{}, error) {
	wrtm, err := ioRuntime(ctx)
	if nil != err {
		return struct{}{}, err
	}
	defer wrtm.Close(ctx) //nolint:errcheck

	wbytes, err := ioWasmBytes(ctx)
	if nil != err {
		return struct{}{}, err
	}

	compiled, err := wrtm.Compile(wbytes)(ctx)
	if nil != err {
		return struct{}{}, err
	}

	instance, err := wrtm.InstantiateDefault()(compiled)(ctx)
	if nil != err {
		return struct{}{}, err
	}

	cfg, err := ioConfig(ctx)
	if nil != err {
		return struct{}{}, err
	}

	conv, err := cfg.InstanceToConverter(instance)
	if nil != err {
		return struct{}{}, err //nolint:wrapcheck
	}

	var cvt u2r.Converter = conv.AsConverter()

	var psource u2r.Read = u2r.IoRdrToRead(os.Stdin)
	var hsink u2r.Write = u2r.IoWtrToWrite(os.Stdout)

	return cvt.ConvertAll(psource)(hsink)(ctx)
}

func main() {
	_, err := sub(context.Background())
	if nil != err {
		slog.Error("unexpected error", "detail", err)
	}
}
