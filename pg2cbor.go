package pg2cbor

import (
	"context"
	"io"
	"iter"
	"strings"
)

type QueryString string

type Query struct {
	SQL  string
	Args []any
}

func (s QueryString) ToQueryNoArgs() Query {
	return Query{SQL: string(s)}
}

type Rows iter.Seq2[[]any, error]

type QueryToRows func(context.Context, Query) Rows

type RowsWriter func(context.Context, Rows) error

type RowWriter func(context.Context, []any) error

func (w RowWriter) ToRowsWriter() RowsWriter {
	return func(ctx context.Context, rows Rows) error {
		for row, err := range rows {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}

			if nil != err {
				return err
			}

			werr := w(ctx, row)
			if nil != werr {
				return werr
			}
		}

		return nil
	}
}

func (q Query) ToRows(ctx context.Context, q2r QueryToRows) Rows {
	return q2r(ctx, q)
}

func (q Query) RowsToWriter(
	ctx context.Context,
	q2r QueryToRows,
	wtr RowsWriter,
) error {
	var rows Rows = q.ToRows(ctx, q2r)
	return wtr(ctx, rows)
}

func ReaderToQueryString(limit int64) func(io.Reader) (string, error) {
	return func(rdr io.Reader) (string, error) {
		lmtd := &io.LimitedReader{R: rdr, N: limit}
		var buf strings.Builder
		_, err := io.Copy(&buf, lmtd)
		return buf.String(), err
	}
}
