#!/bin/bash

bin="./cmd/pgrows2any2cbors/pgrows2any2cbors"

export ENV_PGX_CONN_STR=
export ENV_SQL_SIZE_MAX=1048576

export PGUSER=postgres
export PGHOST=127.0.0.1
export PGPORT=54831

export PGDATABASE=postgres

echo "
	SELECT
		1::SMALLINT,
		2::INTEGER,
		3::BIGINT,
		4.5::REAL,
		5.5::DOUBLE PRECISION,
		NOW(),
		'HELO'::TEXT,
		'{1,2,3}'::SMALLINT[],
		FALSE,
		JSON_BUILD_OBJECT(
			'helo', 'wrld',
			'h', 'w'
		)

	UNION ALL

	SELECT
		6::SMALLINT,
		7::INTEGER,
		8::BIGINT,
		9.5::REAL,
		0.5::DOUBLE PRECISION,
		CLOCK_TIMESTAMP(),
		'helo'::TEXT,
		'{4,5,6}'::SMALLINT[],
		TRUE,
		JSON_BUILD_OBJECT(
			'hello', 'world',
			'hell',  'world'
		)
" |
	"${bin}" |
	python3 -m cbor2.tool --pretty --sequence |
	jq -c
