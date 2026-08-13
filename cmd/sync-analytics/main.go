package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/duckdb/duckdb-go/v2"
	_ "github.com/glebarez/sqlite"
)

// tableSpec はテーブル名、コピーするカラム、UTCに正規化するタイムスタンプカラム。
type tableSpec struct {
	cols     []string
	timeCols map[string]bool
}

var tables = map[string]tableSpec{
	"users": {
		cols:     []string{"id", "name", "display_name", "role", "icon_path", "created_at", "updated_at"},
		timeCols: map[string]bool{"created_at": true, "updated_at": true},
	},
	"api_keys": {
		cols:     []string{"id", "user_id", "name", "enabled", "created_at", "last_used_at"},
		timeCols: map[string]bool{"created_at": true, "last_used_at": true},
	},
	"tickets": {
		cols: []string{"id", "title", "customer", "source", "status", "priority", "deadline",
			"assignee_id", "creator_id", "description", "tags", "template_id", "template_ver",
			"created_at", "updated_at", "closed_at"},
		timeCols: map[string]bool{"created_at": true, "updated_at": true, "closed_at": true},
	},
	"ticket_histories": {
		cols: []string{"id", "ticket_id", "title", "customer", "source", "status", "priority",
			"deadline", "assignee_id", "description", "tags", "stakeholder_ids", "editor_id", "created_at"},
		timeCols: map[string]bool{"created_at": true},
	},
	"ticket_comments": {
		cols:     []string{"id", "ticket_id", "author_id", "body", "created_at"},
		timeCols: map[string]bool{"created_at": true},
	},
	"ticket_timers": {
		cols:     []string{"id", "ticket_id", "assignee_id", "start_at", "end_at", "note"},
		timeCols: map[string]bool{"start_at": true, "end_at": true},
	},
	"ticket_stakeholders": {
		cols: []string{"ticket_id", "user_id"},
	},
	"knowledge_articles": {
		cols:     []string{"id", "title", "body", "tags", "author_id", "created_at", "updated_at"},
		timeCols: map[string]bool{"created_at": true, "updated_at": true},
	},
	"ticket_templates": {
		cols:     []string{"id", "name", "title", "body", "tags", "version", "created_at", "updated_at"},
		timeCols: map[string]bool{"created_at": true, "updated_at": true},
	},
	"template_versions": {
		cols:     []string{"id", "template_id", "version", "name", "title", "body", "tags", "created_at"},
		timeCols: map[string]bool{"created_at": true},
	},
}

func main() {
	dbPath := flag.String("db", envOr("DB_PATH", "data/ticket.db"), "SQLite 主DBのパス")
	outPath := flag.String("out", envOr("ANALYTICS_DB_PATH", "data/analytics.duckdb"), "DuckDB 出力ファイルのパス")
	flag.Parse()

	if err := sync(*dbPath, *outPath); err != nil {
		log.Fatal(err)
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func sync(dbPath, outPath string) error {
	if _, err := os.Stat(dbPath); err != nil {
		return fmt.Errorf("source sqlite db not found: %s", dbPath)
	}

	src, err := sql.Open("sqlite", "file:"+dbPath+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := sql.Open("duckdb", outPath)
	if err != nil {
		return err
	}
	defer dst.Close()

	for table, spec := range tables {
		if err := copyTable(src, dst, table, spec); err != nil {
			return fmt.Errorf("sync %s: %w", table, err)
		}
	}
	log.Printf("sync done → %s", outPath)
	return nil
}

func copyTable(src, dst *sql.DB, table string, spec tableSpec) error {
	if _, err := dst.Exec(fmt.Sprintf("DROP TABLE IF EXISTS %s", table)); err != nil {
		return err
	}

	cols := spec.cols
	ph := make([]string, len(cols))
	for i := range ph {
		ph[i] = "?"
	}

	// DuckDB にテーブルを作る (全て VARCHAR/TIMESTAMP で柔軟に受け、クエリ時に解釈)
	typeNames := make([]string, len(cols))
	for i, c := range cols {
		if spec.timeCols[c] {
			typeNames[i] = "TIMESTAMP"
		} else {
			typeNames[i] = "VARCHAR"
		}
	}
	defs := make([]string, len(cols))
	for i := range cols {
		defs[i] = fmt.Sprintf("%s %s", cols[i], typeNames[i])
	}
	if _, err := dst.Exec(fmt.Sprintf("CREATE TABLE %s (%s)", table, join(defs, ", "))); err != nil {
		return err
	}

	rows, err := src.Query(fmt.Sprintf("SELECT %s FROM %s", join(cols, ", "), table))
	if err != nil {
		return err
	}
	defer rows.Close()

	raw := make([]any, len(cols))
	vals := make([]any, len(cols))
	for i := range raw {
		raw[i] = new(any)
	}
	insert, err := dst.Prepare(fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s)", table, join(cols, ", "), join(ph, ", ")))
	if err != nil {
		return err
	}
	defer insert.Close()

	n := 0
	for rows.Next() {
		if err := rows.Scan(raw...); err != nil {
			return err
		}
		for i, c := range cols {
			v := *(raw[i].(*any))
			if spec.timeCols[c] {
				vals[i] = normalizeTime(v)
			} else {
				vals[i] = v
			}
		}
		if _, err := insert.Exec(vals...); err != nil {
			return err
		}
		n++
	}
	if err := rows.Err(); err != nil {
		return err
	}
	log.Printf("  %s: %d rows", table, n)
	return nil
}

func normalizeTime(v any) any {
	switch t := v.(type) {
	case time.Time:
		return t.UTC()
	case string:
		parsed, err := time.Parse(time.RFC3339Nano, t)
		if err == nil {
			return parsed.UTC()
		}
		for _, layout := range []string{"2006-01-02 15:04:05.999999999-07:00", "2006-01-02 15:04:05"} {
			if p, err := time.Parse(layout, t); err == nil {
				return p.UTC()
			}
		}
		return t // 解析できない値は文字列のまま
	default:
		return v
	}
}

func join(ss []string, sep string) string {
	out := ""
	for i, s := range ss {
		if i > 0 {
			out += sep
		}
		out += s
	}
	return out
}
