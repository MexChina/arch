package database

import (
	"fmt"
	"strings"
)

// DeleteBuilder 删除操作构建器
type DeleteBuilder struct {
	db        *Mysql
	table     string
	wheres    []string
	whereArgs []any
}

// Where 添加WHERE条件
func (d *DeleteBuilder) Where(condition string, args ...any) *DeleteBuilder {
	d.wheres = append(d.wheres, condition)
	d.whereArgs = append(d.whereArgs, args...)
	return d
}

// WhereEq 等值查询快捷方法
func (d *DeleteBuilder) WhereEq(field string, value any) *DeleteBuilder {
	return d.Where(field+" = ?", value)
}

// Exec 执行删除操作
func (d *DeleteBuilder) Exec() error {
	whereClause := ""
	if len(d.wheres) > 0 {
		whereClause = " WHERE " + strings.Join(d.wheres, " AND ")
	}

	query := fmt.Sprintf("DELETE FROM %s%s", d.table, whereClause)
	return d.db.Exec(query, d.whereArgs...)
}
