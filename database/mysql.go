package database

import (
	"database/sql"
	"fmt"
	"strings"
	"sync"

	_ "github.com/go-sql-driver/mysql"
)

// Mysql 数据库连接管理器
type Mysql struct {
	conn     *sql.DB
	mu       sync.RWMutex
	isClosed bool
}

// 全局连接池管理
var (
	instance *Mysql
	once     sync.Once
	mu       sync.RWMutex
)

// NewMysql 创建数据库连接（单例模式，防止重复创建连接）
func NewMysql(DSN string, MaxIdleConns, MaxOpenConns int) *Mysql {
	once.Do(func() {
		instance = createMysqlInstance(DSN, MaxIdleConns, MaxOpenConns)
	})
	return instance
}

// createMysqlInstance 创建数据库连接实例
func createMysqlInstance(DSN string, MaxIdleConns, MaxOpenConns int) *Mysql {
	db, err := sql.Open("mysql", DSN)
	if err != nil {
		panic(fmt.Sprintf("数据库连接失败: %v", err))
	}

	// db.SetConnMaxLifetime(time.Duration(c.ConnMaxLifeTime) * time.Minute)
	db.SetMaxOpenConns(MaxOpenConns)
	db.SetMaxIdleConns(MaxIdleConns)

	// 测试连接
	if err := db.Ping(); err != nil {
		panic(fmt.Sprintf("数据库连接测试失败: %v", err))
	}

	return &Mysql{
		conn:     db,
		isClosed: false,
	}
}

// GetInstance 获取数据库实例（防止重复创建）
func GetInstance() *Mysql {
	mu.RLock()
	defer mu.RUnlock()

	if instance == nil {
		panic("数据库未初始化，请先调用 NewMysql")
	}

	if instance.isClosed {
		panic("数据库连接已关闭")
	}

	return instance
}

// ========== 链式调用接口 ==========

// Table 设置表名 - 查询操作
func (m *Mysql) Table(table string) *QueryBuilder {
	return &QueryBuilder{
		db:    m,
		table: table,
	}
}

// Insert 开始插入操作
func (m *Mysql) Insert(table string) *InsertBuilder {
	return &InsertBuilder{
		db:    m,
		table: table,
		data:  make(map[string]any),
	}
}

// Update 开始更新操作
func (m *Mysql) Update(table string) *UpdateBuilder {
	return &UpdateBuilder{
		db:    m,
		table: table,
		sets:  make(map[string]any),
	}
}

// Delete 开始删除操作
func (m *Mysql) Delete(table string) *DeleteBuilder {
	return &DeleteBuilder{
		db:    m,
		table: table,
	}
}

// Query 查询单条数据
func (m *Mysql) Query(query string, args ...any) (map[string]string, error) {
	m.checkConnection()

	rows, err := m.conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("查询失败: %w, SQL: %s", err, query)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	values := make([]sql.RawBytes, len(columns))
	scanArgs := make([]any, len(columns))
	for i := range values {
		scanArgs[i] = &values[i]
	}

	var result = make(map[string]string)
	found := false

	for rows.Next() {
		if err := rows.Scan(scanArgs...); err != nil {
			return nil, err
		}
		for i, col := range values {
			if col == nil {
				result[columns[i]] = ""
			} else {
				result[columns[i]] = string(col)
			}
		}
		found = true
	}

	if !found {
		return nil, sql.ErrNoRows
	}
	return result, nil
}

// Querys 批量查询
func (m *Mysql) Querys(query string, args ...any) ([]map[string]string, error) {
	m.checkConnection()

	rows, err := m.conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("批量查询失败: %w, SQL: %s", err, query)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	values := make([]sql.RawBytes, len(columns))
	scanArgs := make([]any, len(columns))
	for i := range values {
		scanArgs[i] = &values[i]
	}

	var results []map[string]string
	for rows.Next() {
		if err := rows.Scan(scanArgs...); err != nil {
			return nil, err
		}
		result := make(map[string]string)
		for i, col := range values {
			if col == nil {
				result[columns[i]] = ""
			} else {
				result[columns[i]] = string(col)
			}
		}
		results = append(results, result)
	}
	return results, nil
}

// Exec 执行SQL（INSERT/UPDATE/DELETE）
func (m *Mysql) Exec(query string, args ...any) error {
	m.checkConnection()

	_, err := m.conn.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("执行SQL失败: %w, SQL: %s", err, query)
	}
	return nil
}

// ExecWithResult 执行SQL并返回结果
func (m *Mysql) ExecWithResult(query string, args ...any) (sql.Result, error) {
	m.checkConnection()

	result, err := m.conn.Exec(query, args...)
	if err != nil {
		return nil, fmt.Errorf("执行SQL失败: %w, SQL: %s", err, query)
	}
	return result, nil
}

// ========== 原有的便捷方法 ==========

// FindOneById 根据主键id查询一条数据
func (m *Mysql) FindOneById(table string, id any) (map[string]string, error) {
	return m.Query(fmt.Sprintf("SELECT * FROM %s WHERE id = ?", table), id)
}

// InsertData 写入数据（兼容原有方法）
func (m *Mysql) InsertData(tname string, data map[string]any) (int64, error) {
	var fields []string
	var placeholders []string
	var params []any

	for field, value := range data {
		fields = append(fields, field)
		placeholders = append(placeholders, "?")
		params = append(params, value)
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		tname, strings.Join(fields, ","), strings.Join(placeholders, ","))

	result, err := m.ExecWithResult(query, params...)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// UpdateData 更新数据（兼容原有方法）
func (m *Mysql) UpdateData(tname string, id any, data map[string]any) error {
	var setClauses []string
	var params []any

	for field, value := range data {
		setClauses = append(setClauses, field+" = ?")
		params = append(params, value)
	}
	params = append(params, id)

	query := fmt.Sprintf("UPDATE %s SET %s WHERE id = ?",
		tname, strings.Join(setClauses, ", "))

	return m.Exec(query, params...)
}

// ========== 连接管理方法 ==========

// Handler 获取原生数据库连接（谨慎使用）
func (m *Mysql) Handler() *sql.DB {
	m.checkConnection()
	return m.conn
}

// Ping 检查连接是否有效
func (m *Mysql) Ping() error {
	m.checkConnection()
	return m.conn.Ping()
}

// Stats 获取连接池状态
func (m *Mysql) Stats() sql.DBStats {
	m.checkConnection()
	return m.conn.Stats()
}

// PrintStats 打印连接池状态（用于监控）
func (m *Mysql) PrintStats() {
	stats := m.Stats()
	fmt.Printf("数据库连接池状态:\n")
	fmt.Printf("  最大打开连接: %d\n", stats.MaxOpenConnections)
	fmt.Printf("  打开连接数: %d\n", stats.OpenConnections)
	fmt.Printf("  使用中连接: %d\n", stats.InUse)
	fmt.Printf("  空闲连接: %d\n", stats.Idle)
	fmt.Printf("  等待连接数: %d\n", stats.WaitCount)
	fmt.Printf("  等待时间: %v\n", stats.WaitDuration)
}

// Close 关闭数据库连接
func (m *Mysql) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.isClosed {
		return nil
	}

	m.isClosed = true
	return m.conn.Close()
}

// checkConnection 检查连接状态
func (m *Mysql) checkConnection() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.isClosed {
		panic("数据库连接已关闭")
	}
}

// ========== 事务支持 ==========

// Transact 事务执行（原有方法）
func (m *Mysql) Transact(fn func(session *sql.Tx) error) error {
	m.checkConnection()

	tx, err := m.conn.Begin()
	if err != nil {
		return fmt.Errorf("开始事务失败: %w", err)
	}

	if err := fn(tx); err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			return fmt.Errorf("事务执行失败: %w, 回滚失败: %w", err, rollbackErr)
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交事务失败: %w", err)
	}

	return nil
}

// BeginTx 开始事务
func (m *Mysql) BeginTx() (*sql.Tx, error) {
	m.checkConnection()
	return m.conn.Begin()
}

// ========== 健康检查 ==========

// HealthCheck 健康检查
func (m *Mysql) HealthCheck() bool {
	if m.isClosed {
		return false
	}

	if err := m.Ping(); err != nil {
		return false
	}

	return true
}
