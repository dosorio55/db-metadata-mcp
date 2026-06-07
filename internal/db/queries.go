package db

const (
	ListSchemasQuery = `
		SELECT schema_name
		FROM information_schema.schemata
		WHERE (
			$1::boolean = true
			AND schema_name <> 'information_schema'
			AND schema_name !~ '^pg_'
		) OR (
			$1::boolean = false
			AND schema_name = ANY($2::text[])
		)
		ORDER BY schema_name
	`

	ListTablesQuery = `
		SELECT table_schema, table_name, table_type
		FROM information_schema.tables
		WHERE table_schema = $1
		ORDER BY table_name
	`

	DescribeTableColumnsQuery = `
		SELECT column_name,
		       data_type,
		       is_nullable = 'YES' AS is_nullable,
		       COALESCE(column_default, '') AS column_default,
		       ordinal_position
		FROM information_schema.columns
		WHERE table_schema = $1
		  AND table_name = $2
		ORDER BY ordinal_position
	`

	DescribeTableConstraintsQuery = `
		SELECT tc.constraint_name,
		       tc.constraint_type,
		       COALESCE(array_remove(array_agg(kcu.column_name ORDER BY kcu.ordinal_position), NULL), '{}'::text[]) AS columns
		FROM information_schema.table_constraints tc
		LEFT JOIN information_schema.key_column_usage kcu
		  ON tc.constraint_catalog = kcu.constraint_catalog
		 AND tc.constraint_schema = kcu.constraint_schema
		 AND tc.constraint_name = kcu.constraint_name
		WHERE tc.table_schema = $1
		  AND tc.table_name = $2
		GROUP BY tc.constraint_name, tc.constraint_type
		ORDER BY tc.constraint_name
	`

	DescribeTableIndexesQuery = `
		SELECT idx.relname AS index_name,
		       ix.indisunique,
		       COALESCE(array_agg(att.attname ORDER BY key_cols.ordinality) FILTER (WHERE att.attname IS NOT NULL), '{}'::text[]) AS columns,
		       COALESCE(pg_get_expr(ix.indpred, ix.indrelid), '') AS predicate
		FROM pg_class tbl
		JOIN pg_namespace ns
		  ON ns.oid = tbl.relnamespace
		JOIN pg_index ix
		  ON ix.indrelid = tbl.oid
		JOIN pg_class idx
		  ON idx.oid = ix.indexrelid
		LEFT JOIN LATERAL unnest(ix.indkey) WITH ORDINALITY AS key_cols(attnum, ordinality)
		  ON true
		LEFT JOIN pg_attribute att
		  ON att.attrelid = tbl.oid
		 AND att.attnum = key_cols.attnum
		WHERE ns.nspname = $1
		  AND tbl.relname = $2
		  AND NOT ix.indisprimary
		GROUP BY idx.relname, ix.indisunique, ix.indpred, ix.indrelid
		ORDER BY idx.relname
	`

	TableRelationshipsQuery = `
		SELECT con.conname,
		       src_ns.nspname AS source_schema,
		       src.relname AS source_table,
		       COALESCE(array_agg(src_att.attname ORDER BY src_cols.ordinality), '{}'::text[]) AS source_columns,
		       tgt_ns.nspname AS target_schema,
		       tgt.relname AS target_table,
		       COALESCE(array_agg(tgt_att.attname ORDER BY src_cols.ordinality), '{}'::text[]) AS target_columns
		FROM pg_constraint con
		JOIN pg_class src
		  ON src.oid = con.conrelid
		JOIN pg_namespace src_ns
		  ON src_ns.oid = src.relnamespace
		JOIN pg_class tgt
		  ON tgt.oid = con.confrelid
		JOIN pg_namespace tgt_ns
		  ON tgt_ns.oid = tgt.relnamespace
		LEFT JOIN LATERAL unnest(con.conkey) WITH ORDINALITY AS src_cols(attnum, ordinality)
		  ON true
		LEFT JOIN pg_attribute src_att
		  ON src_att.attrelid = src.oid
		 AND src_att.attnum = src_cols.attnum
		LEFT JOIN LATERAL unnest(con.confkey) WITH ORDINALITY AS tgt_cols(attnum, ordinality)
		  ON tgt_cols.ordinality = src_cols.ordinality
		LEFT JOIN pg_attribute tgt_att
		  ON tgt_att.attrelid = tgt.oid
		 AND tgt_att.attnum = tgt_cols.attnum
		WHERE con.contype = 'f'
		  AND src_ns.nspname = $1
		  AND src.relname = $2
		  AND ((
			$3::boolean = true
			AND tgt_ns.nspname <> 'information_schema'
			AND tgt_ns.nspname !~ '^pg_'
		  ) OR (
			$3::boolean = false
			AND tgt_ns.nspname = ANY($4::text[])
		  ))
		GROUP BY con.conname, src_ns.nspname, src.relname, tgt_ns.nspname, tgt.relname
		ORDER BY con.conname
	`

	TableExistsQuery = `
		SELECT EXISTS (
			SELECT 1
			FROM information_schema.tables
			WHERE table_schema = $1
			  AND table_name = $2
		)
	`
)
