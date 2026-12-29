package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func call(t *testing.T, method, url, token string, change func(*http.Request)) (int, string) {
	t.Helper()
	r, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		r.Header.Set("X-Loca", token)
	}
	if change != nil {
		change(r)
	}
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func TestWindowOnlyObeysItself(t *testing.T) {
	w := newWindow()
	s := httptest.NewServer(w.handler())
	defer s.Close()
	w.addr = strings.TrimPrefix(s.URL, "http://")
	ticket := w.ticket
	w.publish([]row{{port: 53, pid: 9, kind: "sistema", app: "dns", start: "x"}, {port: 5432, pid: 7, kind: "x", app: "Docker", start: "x", engine: true}}, nil)

	if code, body := call(t, "GET", s.URL, "", nil); code != 200 || strings.Contains(body, w.token) || strings.Contains(body, ticket) {
		t.Fatalf("page: %d", code)
	}
	if code, _ := call(t, "POST", s.URL+"/enter", "otro", nil); code != 403 {
		t.Fatal("a wrong ticket must not enter")
	}
	code, token := call(t, "POST", s.URL+"/enter", ticket, nil)
	if code != 200 || token != w.token {
		t.Fatal("the ticket must give the token")
	}
	if code, _ := call(t, "POST", s.URL+"/enter", ticket, nil); code != 403 {
		t.Fatal("the ticket must work once")
	}
	if code, _ := call(t, "POST", s.URL+"/enter", "", nil); code != 403 {
		t.Fatal("a spent ticket must not match an empty one")
	}
	for name, change := range map[string]func(*http.Request){
		"no token":     func(r *http.Request) { r.Header.Del("X-Loca") },
		"other origin": func(r *http.Request) { r.Header.Set("Origin", "http://malo.example") },
		"other host":   func(r *http.Request) { r.Host = "malo.example" },
	} {
		if code, _ := call(t, "POST", s.URL+"/do/stop?id=9%7C", token, change); code != 403 {
			t.Errorf("%s: %d", name, code)
		}
	}
	if code, _ := call(t, "POST", s.URL+"/do/stop?id=9%7C", token, nil); code != 409 {
		t.Errorf("the system must be protected: %d", code)
	}
	if code, _ := call(t, "POST", s.URL+"/do/stop?id=7%7C", token, nil); code != 404 {
		t.Errorf("the Docker engine must not even be there: %d", code)
	}
}

func TestPlainWords(t *testing.T) {
	list := plain([]row{
		{port: 9000, pid: 5, kind: "node", app: "web", cmd: "node node_modules/.bin/vite", start: "x", bind: "127.0.0.1"},
		{port: 9001, pid: 5, kind: "node", app: "web", cmd: "node node_modules/.bin/vite", start: "x", bind: "*"},
		{port: 5432, cid: "abc", kind: "docker", app: "tienda-db", cmd: "postgres:16", bind: "127.0.0.1", via: "docker", target: "5432"},
		{port: 22, pid: 0, kind: "?", app: "de otro usuario", bind: "*"},
	})
	if len(list) != 3 {
		t.Fatalf("%+v", list)
	}
	web, db, other := list[0], list[1], list[2]
	if !strings.HasPrefix(db.What, "Base de datos") || db.URL != "" || !db.Stop {
		t.Errorf("%+v", db)
	}
	if web.What != "Página web en construcción" || web.URL != "http://localhost:9000" || !web.Shared || !strings.Contains(web.Tech, "9000, 9001") {
		t.Errorf("%+v", web)
	}
	if other.Stop || other.Area != "system" {
		t.Errorf("%+v", other)
	}
	if _, err := json.Marshal(list); err != nil {
		t.Error(err)
	}
}
