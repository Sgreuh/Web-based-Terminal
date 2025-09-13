package main

import (
	"html/template"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"sync"
)

var tpl = `
<!DOCTYPE html>
<html>
<head>
<title>Web-based Terminal</title>
<style>
	body { font-family: monospace; margin: 30px; }
	#output { background: #222; color: #fff; padding: 10px; min-height: 200px; }
</style>
</head>
<body>
<h1>Web-based Terminal</h1>
<form method="POST">
	Command: <input name="cmd" autofocus size="40" />
	<button>Run</button>
</form>
<div id="output"><pre>{{.Output}}</pre></div>
</body>
</html>
`

var mu sync.Mutex

func main() {
	http.HandleFunc("/", handleTerminal)
	http.ListenAndServe(":8080", nil)
}

func handleTerminal(w http.ResponseWriter, r *http.Request) {
	var output string
	if r.Method == "POST" {
		r.ParseForm()
		cmdStr := r.FormValue("cmd")
		args := strings.Fields(cmdStr)
		if len(args) > 0 {
			out, err := exec.Command(args[0], args[1:]...).CombinedOutput()
			output = string(out)
			if err != nil {
				output += "\nError: " + err.Error()
			}
		} else {
			output = "No command entered"
		}
	}
	t, _ := template.New("page").Parse(tpl)
	mu.Lock()
	defer mu.Unlock()
	t.Execute(w, map[string]string{"Output": output})
}