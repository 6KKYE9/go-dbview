package main

import (
	"database/sql"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

// 列出数据库里的所有表名。
func listTables(db *sql.DB) ([]string, error) {
	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		tables = append(tables, name)
	}
	return tables, rows.Err()
}

// 取表的结构（列名 + 类型）。
func tableSchema(db *sql.DB, table string) ([]string, error) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		// 表名没法参数化，先做个最基础的清洗防注入（只允许标识符字符）
		if !validIdent(table) {
			return nil, fmt.Errorf("非法表名: %s", table)
		}
		return nil, err
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		cols = append(cols, fmt.Sprintf("%s %s", name, ctype))
	}
	return cols, rows.Err()
}

// 取表里前 n 行，返回列名和行数据（都转成字符串方便打印）。
func preview(db *sql.DB, table string, n int) (columns []string, rows [][]string, err error) {
	if !validIdent(table) {
		return nil, nil, fmt.Errorf("非法表名: %s", table)
	}
	query := fmt.Sprintf("SELECT * FROM %s LIMIT %d", table, n)
	rrows, err := db.Query(query)
	if err != nil {
		return nil, nil, err
	}
	defer rrows.Close()

	colTypes, err := rrows.Columns()
	if err != nil {
		return nil, nil, err
	}
	columns = colTypes

	for rrows.Next() {
		vals := make([]sql.NullString, len(colTypes))
		ptrs := make([]interface{}, len(colTypes))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rrows.Scan(ptrs...); err != nil {
			return nil, nil, err
		}
		row := make([]string, len(colTypes))
		for i, v := range vals {
			if v.Valid {
				row[i] = v.String
			} else {
				row[i] = "NULL"
			}
		}
		rows = append(rows, row)
	}
	return columns, rows, rrows.Err()
}

// 执行一条只读 SELECT，返回结果集（给 Web 端点用）。
func runQuery(db *sql.DB, query string) (columns []string, rows [][]string, err error) {
	q := strings.TrimSpace(query)
	if !strings.HasPrefix(strings.ToUpper(q), "SELECT") && !strings.HasPrefix(strings.ToUpper(q), "PRAGMA") {
		return nil, nil, fmt.Errorf("只支持 SELECT / PRAGMA 查询")
	}
	rrows, err := db.Query(q)
	if err != nil {
		return nil, nil, err
	}
	defer rrows.Close()
	colTypes, err := rrows.Columns()
	if err != nil {
		return nil, nil, err
	}
	columns = colTypes
	for rrows.Next() {
		vals := make([]sql.NullString, len(colTypes))
		ptrs := make([]interface{}, len(colTypes))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rrows.Scan(ptrs...); err != nil {
			return nil, nil, err
		}
		row := make([]string, len(colTypes))
		for i, v := range vals {
			if v.Valid {
				row[i] = v.String
			} else {
				row[i] = "NULL"
			}
		}
		rows = append(rows, row)
	}
	return columns, rows, rrows.Err()
}

// 标识符只允许字母、数字、下划线，挡掉 SQL 注入。
func validIdent(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !(r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
			return false
		}
	}
	return true
}
