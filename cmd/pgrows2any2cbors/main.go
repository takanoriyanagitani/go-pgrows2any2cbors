package main

import (
	"bufio"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strconv"

	p2 "github.com/jackc/pgx/v5/pgxpool"
	pc "github.com/takanoriyanagitani/go-pgrows2any2cbors"
	qj "github.com/takanoriyanagitani/go-pgrows2any2cbors/io/db/pg/q2rows/jc"
	rf "github.com/takanoriyanagitani/go-pgrows2any2cbors/io/ser/cbor/rows2wtr/fa"
)

var pgxpoolConnStr string = os.Getenv("ENV_PGX_CONN_STR")

var ssqlSizeMax string = os.Getenv("ENV_SQL_SIZE_MAX")

func sub(ctx context.Context) error {
	slog.Info("setting up", "ENV_PGX_CONN_STR", pgxpoolConnStr)
	slog.Info("setting up", "ENV_SQL_SIZE_MAX", ssqlSizeMax)

	isqlSizeMax, err := strconv.Atoi(ssqlSizeMax)
	if nil != err {
		return err
	}

	pool, err := p2.New(ctx, pgxpoolConnStr)
	if nil != err {
		return err
	}
	defer pool.Close()

	var q2r pc.QueryToRows = qj.PgPool{Pool: pool}.ToQueryToRows()

	var rdr2qstr func(io.Reader) (string, error) = pc.ReaderToQueryString(
		int64(isqlSizeMax),
	)
	qstr, err := rdr2qstr(os.Stdin)
	if nil != err {
		return err
	}

	slog.Info("setup done", "sql size max", isqlSizeMax)
	slog.Info("setup done", "sql", qstr)

	var bwtr *bufio.Writer = bufio.NewWriter(os.Stdout)
	var rwtr pc.RowWriter = rf.IoWtrToRowWriter(bwtr)
	var rowsWtr pc.RowsWriter = rwtr.ToRowsWriter()

	qstring := pc.QueryString(qstr)
	var query pc.Query = qstring.ToQueryNoArgs()

	return errors.Join(
		query.RowsToWriter(
			ctx,
			q2r,
			rowsWtr,
		),
		bwtr.Flush(),
	)
}

func main() {
	err := sub(context.Background())
	if nil != err {
		slog.Error("error got", "err", err)
	}
}
