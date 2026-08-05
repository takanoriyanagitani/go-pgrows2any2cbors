package rows2wtr

import (
	"context"
	"io"

	fa "github.com/fxamacker/cbor/v2"
	pc "github.com/takanoriyanagitani/go-pgrows2any2cbors"
)

type Encoder struct{ *fa.Encoder }

func (e Encoder) ToRowWriter() pc.RowWriter {
	return func(_ context.Context, row []any) error {
		return e.Encoder.Encode(row)
	}
}

func IoWtrToRowWriter(wtr io.Writer) pc.RowWriter {
	return Encoder{Encoder: fa.NewEncoder(wtr)}.
		ToRowWriter()
}
