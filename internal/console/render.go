package console

import "net/http"

func writeHTML(w http.ResponseWriter, content string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(content))
}

func pageLayout(title, body string) string {
	return `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>` + title + `</title>
<style>
body{font-family:system-ui,"Microsoft YaHei",sans-serif;margin:0;background:#f5f7f6;color:#22303c}
header{background:#0f5132;color:#fff;padding:14px 22px;display:flex;gap:18px;align-items:center}
header a{color:#d8f3e4;text-decoration:none;margin-right:14px}
main{max-width:1100px;margin:22px auto;padding:0 16px}
table{border-collapse:collapse;width:100%;background:#fff;box-shadow:0 1px 3px rgba(0,0,0,.12)}
th,td{border:1px solid #dfe6e2;padding:8px 10px;text-align:left;font-size:14px}
th{background:#e9f4ee}
.card{background:#fff;border-radius:8px;padding:16px;box-shadow:0 1px 3px rgba(0,0,0,.12);margin-bottom:18px}
button{background:#0f5132;color:#fff;border:0;padding:8px 14px;border-radius:6px;cursor:pointer}
input,select{padding:7px;border:1px solid #c4d0ca;border-radius:6px}
.muted{color:#6b7a73}
</style>
</head>
<body>
<header>
<strong>FarmCtl 智慧农业大棚环境控制</strong>
<a href="/">总览</a>
<a href="/greenhouses">大棚</a>
<a href="/climate">环境</a>
<a href="/harvest">采收</a>
<a href="/audit">审计</a>
</header>
<main>
` + body + `
</main>
</body>
</html>`
}
