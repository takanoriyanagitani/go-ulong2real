package ulong2real

import (
	"context"
	"errors"
	"io"
)

type InOut struct {
	In  [65536]byte
	Out [32768]byte
}

func (i *InOut) ReadPage(rdr io.Reader) error {
	_, err := io.ReadFull(rdr, i.In[:])
	return err //nolint:wrapcheck
}

func (i *InOut) WriteHalf(wtr io.Writer) error {
	_, err := wtr.Write(i.Out[:])
	return err //nolint:wrapcheck
}

type Converter func(*InOut) func(context.Context) (struct{}, error)

type Read func(*InOut) func(context.Context) (struct{}, error)
type Write func(*InOut) func(context.Context) (struct{}, error)

func IoRdrToRead(rdr io.Reader) Read {
	return func(buf *InOut) func(context.Context) (struct{}, error) {
		return func(_ context.Context) (struct{}, error) {
			return struct{}{}, buf.ReadPage(rdr)
		}
	}
}

func IoWtrToWrite(wtr io.Writer) Write {
	return func(buf *InOut) func(context.Context) (struct{}, error) {
		return func(_ context.Context) (struct{}, error) {
			return struct{}{}, buf.WriteHalf(wtr)
		}
	}
}

func (c Converter) ConvertAll(
	rdr Read,
) func(Write) func(context.Context) (struct{}, error) {
	return func(wtr Write) func(context.Context) (struct{}, error) {
		return func(ctx context.Context) (struct{}, error) {
			var buf InOut

			for {
				select {
				case <-ctx.Done():
					return struct{}{}, ctx.Err()
				default:
				}

				_, rerr := rdr(&buf)(ctx)
				if errors.Is(rerr, io.EOF) {
					return struct{}{}, nil
				}
				if nil != rerr {
					return struct{}{}, rerr
				}

				_, cerr := c(&buf)(ctx)
				if nil != cerr {
					return struct{}{}, cerr
				}

				_, werr := wtr(&buf)(ctx)
				if nil != werr {
					return struct{}{}, werr
				}
			}
		}
	}
}
