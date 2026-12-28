package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

func die(v any) { fmt.Fprintln(os.Stderr, v); os.Exit(1) }
func main() {
	a := os.Args[1:]
	if len(a) == 0 {
		die("wolf list [query] | get ID [revision] | put ID revision file.json | history ID | comments ID | comment ID revision text | graph ID [event] | png ID file.png [event] | csv ID file.csv | import-csv ID revision file.csv")
	}
	client := http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	call := func(method, path, rev string, data []byte) []byte {
		req, e := http.NewRequest(method, "http://127.0.0.1:8787/api/v1/cases"+path, bytes.NewReader(data))
		if e != nil {
			die(e)
		}
		req.Header.Set("Authorization", "Bearer "+os.Getenv("WOLF_TOKEN"))
		req.Header.Set("X-Wolf", "1")
		if rev != "" {
			req.Header.Set("If-Match", strconv.Quote(rev))
		}
		resp, e := client.Do(req)
		if e != nil {
			die(e)
		}
		defer resp.Body.Close()
		b, e := io.ReadAll(resp.Body)
		if e != nil {
			die(e)
		}
		if resp.StatusCode >= 300 {
			die(resp.Status + " " + string(b))
		}
		if tag := resp.Header.Get("ETag"); tag != "" {
			fmt.Fprintln(os.Stderr, "revision", tag)
		}
		return b
	}
	if a[0] == "list" {
		os.Stdout.Write(call("GET", "?q="+url.QueryEscape(strings.Join(a[1:], " ")), "", nil))
		return
	}
	if len(a) < 2 {
		die("missing ID")
	}
	p := "/" + url.PathEscape(a[1])
	method, rev, file := "GET", "", ""
	var data []byte
	switch a[0] {
	case "put", "comment", "import-csv":
		if len(a) != 4 {
			die("need ID revision and file or text")
		}
		rev = a[2]
		method = "PUT"
		if a[0] == "comment" {
			p += "/comments"
			method = "POST"
			data = []byte(a[3])
			break
		}
		b, e := os.ReadFile(a[3])
		if e != nil {
			die(e)
		}
		data = b
		if a[0] == "import-csv" {
			rows, e := csv.NewReader(bytes.NewReader(b)).ReadAll()
			if e != nil {
				die(e)
			}
			if len(rows) < 2 || strings.Join(rows[0], ",") != "ID,Kind,Name" || len(rows[0]) != 3 {
				die("expected ID,Kind,Name")
			}
			var c map[string]json.RawMessage
			if e = json.Unmarshal(call("GET", p+"?rev="+url.QueryEscape(rev), "", nil), &c); e != nil {
				die(e)
			}
			var entities []map[string]json.RawMessage
			if e = json.Unmarshal(c["Entities"], &entities); e != nil {
				die(e)
			}
			for _, r := range rows[1:] {
				row := map[string]json.RawMessage{}
				for i, k := range rows[0] {
					row[k], _ = json.Marshal(r[i])
				}
				entities = append(entities, row)
			}
			c["Entities"], _ = json.Marshal(entities)
			data, _ = json.Marshal(c)
		}
	case "get":
		if len(a) > 2 {
			p += "?rev=" + url.QueryEscape(a[2])
		}
	case "history", "comments":
		p += "/" + a[0]
	case "graph", "png", "csv":
		index := 2
		p += "/graph"
		if a[0] != "graph" {
			if len(a) < 3 {
				die("missing output file")
			}
			file = a[2]
			index = 3
			if a[0] == "png" {
				p += ".png"
			} else {
				p = strings.TrimSuffix(p, "graph") + "entities.csv"
			}
		}
		if len(a) > index {
			p += "?event=" + url.QueryEscape(a[index])
		}
	default:
		die("unknown command")
	}
	result := call(method, p, rev, data)
	if file != "" {
		if e := os.WriteFile(file, result, 0600); e != nil {
			die(e)
		}
	} else {
		os.Stdout.Write(result)
	}
}
