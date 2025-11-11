package database

import (
	"fmt"
	"strings"
)

// InsertBuilder 插入操作构建器
type InsertBuilder struct {
	db     *Mysql
	table  string
	data   map[string]any
	ignore bool // 是否使用 INSERT IGNORE
}

// Value 设置单个字段值
func (i *InsertBuilder) Value(field string, value any) *InsertBuilder {
	i.data[field] = value
	return i
}

// Values 批量设置字段值
func (i *InsertBuilder) Values(data map[string]any) *InsertBuilder {
	for field, value := range data {
		i.data[field] = value
	}
	return i
}

// Ignore 设置使用 INSERT IGNORE
func (i *InsertBuilder) Ignore() *InsertBuilder {
	i.ignore = true
	return i
}

// Exec 执行插入操作，返回插入的ID
func (i *InsertBuilder) Exec() (int64, error) {
	if len(i.data) == 0 {
		return 0, fmt.Errorf("没有设置插入数据")
	}

	var fields []string
	var placeholders []string
	var values []any

	for field, value := range i.data {
		fields = append(fields, field)
		placeholders = append(placeholders, "?")
		values = append(values, value)
	}

	insertType := "INSERT"
	if i.ignore {
		insertType = "INSERT IGNORE"
	}

	query := fmt.Sprintf("%s INTO %s (%s) VALUES (%s)",
		insertType,
		i.table,
		strings.Join(fields, ", "),
		strings.Join(placeholders, ", "))

	result, err := i.db.conn.Exec(query, values...)
	if err != nil {
		return 0, fmt.Errorf("插入失败: %w, SQL: %s, 参数: %v", err, query, values)
	}

	return result.LastInsertId()
}

// ExecWithAffected 执行插入操作，返回影响的行数
func (i *InsertBuilder) ExecWithAffected() (int64, error) {
	if len(i.data) == 0 {
		return 0, fmt.Errorf("没有设置插入数据")
	}

	var fields []string
	var placeholders []string
	var values []any

	for field, value := range i.data {
		fields = append(fields, field)
		placeholders = append(placeholders, "?")
		values = append(values, value)
	}

	insertType := "INSERT"
	if i.ignore {
		insertType = "INSERT IGNORE"
	}

	query := fmt.Sprintf("%s INTO %s (%s) VALUES (%s)",
		insertType,
		i.table,
		strings.Join(fields, ", "),
		strings.Join(placeholders, ", "))

	result, err := i.db.conn.Exec(query, values...)
	if err != nil {
		return 0, fmt.Errorf("插入失败: %w", err)
	}

	return result.RowsAffected()
}
