package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/stjoseph-khulna/school-website/backend/models"
	"github.com/stjoseph-khulna/school-website/backend/utils"
)

type SchoolRepo struct{ DB *sql.DB }

func (r *SchoolRepo) Get(ctx context.Context) (map[string]any, error) {
	cols := make([]string, 0, len(models.SchoolInfo.Fields)+1)
	for _, f := range models.SchoolInfo.Fields {
		cols = append(cols, f.Name)
	}
	cols = append(cols, "updated_at")
	rows, err := r.DB.QueryContext(ctx, "SELECT "+strings.Join(cols, ", ")+" FROM school_information WHERE id = 1")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items, err := ScanMaps(rows, models.SchoolInfo)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, utils.ErrNotFound
	}
	return items[0], nil
}

func (r *SchoolRepo) Update(ctx context.Context, values map[string]any, adminID int64) error {
	cols, args := orderedValues(models.SchoolInfo, values)
	sets := make([]string, 0, len(cols)+1)
	for i, c := range cols {
		sets = append(sets, fmt.Sprintf("%s = $%d", c, i+1))
	}
	args = append(args, adminID)
	sets = append(sets, fmt.Sprintf("updated_by = $%d", len(args)))
	_, err := r.DB.ExecContext(ctx, "UPDATE school_information SET "+strings.Join(sets, ", ")+" WHERE id = 1", args...)
	return utils.TranslateDBError(err)
}
