// Package repositories contains all SQL. Every query uses $n placeholders
// (parameterized queries) so user input is never interpolated into SQL text.
package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

// ResourceRepo implements CRUD for any models.Resource.
// Identifiers (table/column names) come only from the static whitelist in
// models.Resources; values are always bound parameters.
type ResourceRepo struct{ DB *sql.DB }

type ListOptions struct {
	Search  string
	Filters map[string]any // column -> value (columns validated by caller)
	Public  bool
	Limit   int
	Offset  int
}

func selectColumns(res *models.Resource) string {
	cols := []string{"id"}
	for _, f := range res.Fields {
		cols = append(cols, f.Name)
	}
	cols = append(cols, "created_at", "updated_at")
	return strings.Join(cols, ", ")
}

// EscapeLike escapes LIKE wildcards so a search for "50%" is literal.
func EscapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func (r *ResourceRepo) List(ctx context.Context, res *models.Resource, opt ListOptions) ([]map[string]any, int64, error) {
	var where []string
	var args []any

	if opt.Public && res.PublicFilter != "" {
		where = append(where, res.PublicFilter)
	}
	if opt.Search != "" {
		args = append(args, "%"+EscapeLike(opt.Search)+"%")
		var ors []string
		for _, f := range res.Fields {
			if f.Searchable {
				ors = append(ors, fmt.Sprintf("%s ILIKE $%d", f.Name, len(args)))
			}
		}
		if len(ors) > 0 {
			where = append(where, "("+strings.Join(ors, " OR ")+")")
		}
	}
	keys := make([]string, 0, len(opt.Filters))
	for k := range opt.Filters {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if _, ok := res.Field(k); !ok { // defence in depth: never trust a column name
			return nil, 0, fmt.Errorf("unknown filter column %q", k)
		}
		args = append(args, opt.Filters[k])
		where = append(where, fmt.Sprintf("%s = $%d", k, len(args)))
	}

	q := "SELECT " + selectColumns(res) + ", COUNT(*) OVER() AS total_count FROM " + res.Table
	if len(where) > 0 {
		q += " WHERE " + strings.Join(where, " AND ")
	}
	args = append(args, opt.Limit, opt.Offset)
	q += fmt.Sprintf(" ORDER BY %s LIMIT $%d OFFSET $%d", res.OrderBy, len(args)-1, len(args))

	rows, err := r.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items, err := ScanMaps(rows, res)
	if err != nil {
		return nil, 0, err
	}
	var total int64
	for _, it := range items {
		if t, ok := it["total_count"].(int64); ok {
			total = t
		}
		delete(it, "total_count")
	}
	return items, total, nil
}

func (r *ResourceRepo) Get(ctx context.Context, res *models.Resource, id int64, public bool) (map[string]any, error) {
	q := "SELECT " + selectColumns(res) + " FROM " + res.Table + " WHERE id = $1"
	if public && res.PublicFilter != "" {
		q += " AND " + res.PublicFilter
	}
	rows, err := r.DB.QueryContext(ctx, q, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items, err := ScanMaps(rows, res)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, utils.ErrNotFound
	}
	return items[0], nil
}

// Create inserts validated values and returns the new id.
// values keys must already be whitelisted by services.ValidateResource.
func (r *ResourceRepo) Create(ctx context.Context, res *models.Resource, values map[string]any) (int64, error) {
	cols, args := orderedValues(res, values)
	ph := make([]string, len(cols))
	for i := range cols {
		ph[i] = fmt.Sprintf("$%d", i+1)
	}
	q := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) RETURNING id", res.Table, strings.Join(cols, ", "), strings.Join(ph, ", "))
	var id int64
	if err := r.DB.QueryRowContext(ctx, q, args...).Scan(&id); err != nil {
		return 0, utils.TranslateDBError(err)
	}
	return id, nil
}

func (r *ResourceRepo) Update(ctx context.Context, res *models.Resource, id int64, values map[string]any) error {
	cols, args := orderedValues(res, values)
	sets := make([]string, len(cols))
	for i, c := range cols {
		sets[i] = fmt.Sprintf("%s = $%d", c, i+1)
	}
	args = append(args, id)
	q := fmt.Sprintf("UPDATE %s SET %s WHERE id = $%d", res.Table, strings.Join(sets, ", "), len(args))
	result, err := r.DB.ExecContext(ctx, q, args...)
	if err != nil {
		return utils.TranslateDBError(err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return utils.ErrNotFound
	}
	return nil
}

func (r *ResourceRepo) Delete(ctx context.Context, res *models.Resource, id int64) error {
	result, err := r.DB.ExecContext(ctx, "DELETE FROM "+res.Table+" WHERE id = $1", id)
	if err != nil {
		return utils.TranslateDBError(err)
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return utils.ErrNotFound
	}
	return nil
}

// orderedValues returns columns in schema order (stable SQL) with their values.
func orderedValues(res *models.Resource, values map[string]any) ([]string, []any) {
	var cols []string
	var args []any
	for _, f := range res.Fields {
		if v, ok := values[f.Name]; ok {
			cols = append(cols, f.Name)
			args = append(args, v)
		}
	}
	return cols, args
}

// ScanMaps turns rows into JSON-friendly maps. DATE columns are formatted as
// YYYY-MM-DD; []byte becomes string.
func ScanMaps(rows *sql.Rows, res *models.Resource) ([]map[string]any, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	dateCols := map[string]bool{}
	if res != nil {
		for _, f := range res.Fields {
			if f.Type == models.FDate {
				dateCols[f.Name] = true
			}
		}
	}
	out := []map[string]any{}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		m := make(map[string]any, len(cols))
		for i, c := range cols {
			switch v := vals[i].(type) {
			case []byte:
				m[c] = string(v)
			case time.Time:
				if dateCols[c] {
					m[c] = v.Format("2006-01-02")
				} else {
					m[c] = v
				}
			default:
				m[c] = v
			}
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
