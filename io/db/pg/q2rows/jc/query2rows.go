package query2rows

import (
	"context"

	p2 "github.com/jackc/pgx/v5/pgxpool"
	pc "github.com/takanoriyanagitani/go-pgrows2any2cbors"
)

type PgPool struct{ *p2.Pool }

func (p PgPool) ToQueryToRows() pc.QueryToRows {
	return func(ctx context.Context, query pc.Query) pc.Rows {
		return func(yield func([]any, error) bool) {
			var sql string = query.SQL
			var args []any = query.Args

			prows, err := p.Pool.Query(ctx, sql, args...)
			if nil != err {
				yield(nil, err)
				return
			}
			defer prows.Close()

			for prows.Next() {
				acols, err := prows.Values()
				if !yield(acols, err) {
					return
				}
			}

			prows.Close()

			nerr := prows.Err()
			if nil != nerr {
				yield(nil, nerr)
			}
		}
	}
}
