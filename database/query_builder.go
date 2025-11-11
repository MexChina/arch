package database

import (
	"fmt"
	"strings"
)

// QueryBuilder 查询构建器
type QueryBuilder struct {
	db        *Mysql
	table     string
	wheres    []string
	whereArgs []any
	columns   []string
	orderBy   string
	limit     int
	offset    int
}

// Select 设置查询字段
func (q *QueryBuilder) Select(columns ...string) *QueryBuilder {
	q.columns = columns
	return q
}

// Where 添加WHERE条件
func (q *QueryBuilder) Where(condition string, args ...any) *QueryBuilder {
	q.wheres = append(q.wheres, condition)
	q.whereArgs = append(q.whereArgs, args...)
	return q
}

// WhereEq 等值查询快捷方法
func (q *QueryBuilder) WhereEq(field string, value any) *QueryBuilder {
	return q.Where(field+" = ?", value)
}

// WhereIn IN查询快捷方法
func (q *QueryBuilder) WhereIn(field string, values []any) *QueryBuilder {
	if len(values) == 0 {
		return q
	}
	placeholders := strings.Repeat("?,", len(values))
	return q.Where(field+" IN ("+placeholders[:len(placeholders)-1]+")", values...)
}

// OrderBy 设置排序
func (q *QueryBuilder) OrderBy(order string) *QueryBuilder {
	q.orderBy = order
	return q
}

// Limit 设置限制
func (q *QueryBuilder) Limit(limit int) *QueryBuilder {
	q.limit = limit
	return q
}

// Offset 设置偏移
func (q *QueryBuilder) Offset(offset int) *QueryBuilder {
	q.offset = offset
	return q
}

// buildQuery 构建SQL查询
func (q *QueryBuilder) buildQuery() (string, []any) {
	// 构建SELECT部分
	columns := "*"
	if len(q.columns) > 0 {
		columns = strings.Join(q.columns, ", ")
	}

	// 构建基础查询
	query := fmt.Sprintf("SELECT %s FROM %s", columns, q.table)

	// 构建WHERE条件
	args := q.whereArgs
	if len(q.wheres) > 0 {
		query += " WHERE " + strings.Join(q.wheres, " AND ")
	}

	// 构建ORDER BY
	if q.orderBy != "" {
		query += " ORDER BY " + q.orderBy
	}

	// 构建LIMIT和OFFSET
	if q.limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", q.limit)
		if q.offset > 0 {
			query += fmt.Sprintf(" OFFSET %d", q.offset)
		}
	}

	return query, args
}

// Find 查询单条记录
func (q *QueryBuilder) Find() (map[string]string, error) {
	// 自动添加LIMIT 1
	q.limit = 1
	query, args := q.buildQuery()
	return q.db.Query(query, args...)
}

// FindAll 查询多条记录
func (q *QueryBuilder) FindAll() ([]map[string]string, error) {
	query, args := q.buildQuery()
	return q.db.Querys(query, args...)
}

// Count 统计数量
func (q *QueryBuilder) Count() (int64, error) {
	// 保存原有的columns
	originalColumns := q.columns

	// 设置COUNT查询
	q.columns = []string{"COUNT(*)"}
	query, args := q.buildQuery()

	// 恢复原有columns
	q.columns = originalColumns

	row, err := q.db.Query(query, args...)
	if err != nil {
		return 0, err
	}

	if count, ok := row["COUNT(*)"]; ok {
		return stringToInt64(count), nil
	}
	return 0, nil
}

// stringToInt64 字符串转int64
func stringToInt64(s string) int64 {
	var result int64
	fmt.Sscanf(s, "%d", &result)
	return result
}
