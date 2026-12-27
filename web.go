package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"time"
)

func startWeb(db *sql.DB, addr string) {
	mux := http.NewServeMux()

	// 首页：列出表，点表名看预览
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tables, err := listTables(db)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		fmt.Fprintf(w, "<h1>数据库浏览</h1><ul>")
		for _, t := range tables {
			fmt.Fprintf(w, `<li><a href="/table?name=%s">%s</a></li>`, t, t)
		}
		fmt.Fprintf(w, "</ul>")
	})

	// 表预览页
	mux.HandleFunc("/table", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		cols, rows, err := preview(db, name, 50)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		fmt.Fprintf(w, "<h1>%s</h1><table border=1>", html.EscapeString(name))
		fmt.Fprint(w, "<tr>")
		for _, c := range cols {
			fmt.Fprintf(w, "<th>%s</th>", html.EscapeString(c))
		}
		fmt.Fprint(w, "</tr>")
		for _, row := range rows {
			fmt.Fprint(w, "<tr>")
			for _, cell := range row {
				fmt.Fprintf(w, "<td>%s</td>", html.EscapeString(cell))
			}
			fmt.Fprint(w, "</tr>")
		}
		fmt.Fprint(w, "</table>")
	})

	// 查询接口（只读），返回 JSON
	mux.HandleFunc("/api/query", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		cols, rows, err := runQuery(db, q)
		if err != nil {
			w.WriteHeader(400)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"columns": cols,
			"rows":    rows,
		})
	})

	fmt.Printf("Web 界面在 %s\n", addr)
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	srv.ListenAndServe()
}
