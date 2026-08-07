package main

import (
	"database/sql"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	dbPath := flag.String("db", "", "SQLite 数据库文件路径")
	serve := flag.Bool("serve", false, "启动 Web 界面")
	addr := flag.String("addr", ":8081", "Web 监听地址")
	table := flag.String("table", "", "要预览的表名")
	limit := flag.Int("n", 10, "预览行数")
	flag.Parse()

	if *dbPath == "" {
		fmt.Println("用法: go-dbview -db <文件> [子命令]")
		return
	}

	db, err := sql.Open("sqlite", *dbPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "打开数据库失败:", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		fmt.Fprintln(os.Stderr, "连接数据库失败:", err)
		os.Exit(1)
	}

	if *serve {
		startWeb(db, *addr)
		return
	}

	if *table != "" {
		cols, rows, err := preview(db, *table, *limit)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printTable(cols, rows)
		return
	}

	// 默认列出表
	tables, err := listTables(db)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("表:")
	for _, t := range tables {
		cols, _ := tableSchema(db, t)
		fmt.Printf("  %s (%s)\n", t, strings.Join(cols, ", "))
	}
}

func printTable(cols []string, rows [][]string) {
	fmt.Println(strings.Join(cols, " | "))
	fmt.Println(strings.Repeat("-", 40))
	for _, r := range rows {
		fmt.Println(strings.Join(r, " | "))
	}
}
