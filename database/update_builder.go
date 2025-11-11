package database

import (
	"fmt"
	"strings"
)

// UpdateBuilder 更新操作构建器
type UpdateBuilder struct {
	db        *Mysql
	table     string
	sets      map[string]any
	wheres    []string
	whereArgs []any
}

// Set 设置更新字段
func (u *UpdateBuilder) Set(field string, value any) *UpdateBuilder {
	u.sets[field] = value
	return u
}

// SetMap 批量设置更新字段
func (u *UpdateBuilder) SetMap(data map[string]any) *UpdateBuilder {
	for field, value := range data {
		u.sets[field] = value
	}
	return u
}

// Where 添加WHERE条件
func (u *UpdateBuilder) Where(condition string, args ...any) *UpdateBuilder {
	u.wheres = append(u.wheres, condition)
	u.whereArgs = append(u.whereArgs, args...)
	return u
}

// WhereEq 等值查询快捷方法
func (u *UpdateBuilder) WhereEq(field string, value any) *UpdateBuilder {
	return u.Where(field+" = ?", value)
}

// Exec 执行更新操作
func (u *UpdateBuilder) Exec() error {
	if len(u.sets) == 0 {
		return fmt.Errorf("没有设置更新字段")
	}

	// 构建SET部分
	var setClauses []string
	var setArgs []any
	for field, value := range u.sets {
		setClauses = append(setClauses, field+" = ?")
		setArgs = append(setArgs, value)
	}

	// 构建WHERE部分
	whereClause := ""
	whereArgs := u.whereArgs
	if len(u.wheres) > 0 {
		whereClause = " WHERE " + strings.Join(u.wheres, " AND ")
	}

	// 合并参数
	allArgs := append(setArgs, whereArgs...)

	query := fmt.Sprintf("UPDATE %s SET %s%s", u.table, strings.Join(setClauses, ", "), whereClause)
	return u.db.Exec(query, allArgs...)
}
