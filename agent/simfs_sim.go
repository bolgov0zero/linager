//go:build sim

package agent

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/bolgov0zero/linager/internal/protocol"
)

// The file manager and the terminal of the development simulator: a made-up Debian host instead of the computer the simulator
// runs on (the real modules would show its files and its shell). Only in the sim build, see simcmds_sim.go.

func init() {
	prev := devCommands
	if prev == nil {
		prev = map[string]CmdFunc{}
	}
	prev["files.list"] = simFilesList
	prev["files.read"] = simFilesRead
	prev["files.stat"] = simFilesStat
	prev["files.du"] = func(context.Context, json.RawMessage, bool) (any, error) {
		return map[string]any{"size": int64(48 << 20), "files": 312, "dirs": 41, "truncated": false}, nil
	}
	for _, c := range []string{"files.write", "files.mkdir", "files.create", "files.delete", "files.rename", "files.move", "files.copy", "files.chmod", "files.chown"} {
		prev[c] = func(context.Context, json.RawMessage, bool) (any, error) { return map[string]bool{"ok": true}, nil }
	}
	// the check of a web resource: every address answers 200, Prometheus slowly
	prev["proxy.check"] = func(_ context.Context, raw json.RawMessage, _ bool) (any, error) {
		var p protocol.ProxyCheck
		_ = json.Unmarshal(raw, &p)
		ms := 12 + len(p.URL)*7%120
		if strings.Contains(p.URL, "9090") {
			ms = 1840
		}
		return protocol.ProxyCheckResult{Code: 200, Status: "OK", MS: ms}, nil
	}
	prev["proxy.dial"] = func(_ context.Context, raw json.RawMessage, _ bool) (any, error) {
		var p protocol.ProxyDial
		_ = json.Unmarshal(raw, &p)
		return protocol.ProxyDialResult{MS: 3 + p.Port%17}, nil
	}
	devCommands = prev
	if devStreams == nil {
		devStreams = map[string]StreamFunc{}
	}
	devStreams["terminal"] = simTerminal
}

var simNow = time.Now()

func simE(name, typ string, size int64, mode, owner string, ago time.Duration) FileEntry {
	perm := map[string]string{"0755": "-rwxr-xr-x", "0644": "-rw-r--r--", "0600": "-rw-------", "0750": "-rwxr-x---"}[mode]
	if typ == "dir" {
		perm = "d" + perm[1:]
	}
	return FileEntry{Name: name, Type: typ, Size: size, Mode: mode, ModeStr: perm, Owner: owner, Group: owner, MTime: simNow.Add(-ago).Unix()}
}

func simD(name string, days int) FileEntry {
	return simE(name, "dir", 4096, "0755", "root", time.Duration(days)*24*time.Hour)
}

func simF(name string, size int64, days int) FileEntry {
	return simE(name, "file", size, "0644", "root", time.Duration(days)*24*time.Hour+3*time.Hour)
}

var simTree = map[string][]FileEntry{
	"/": {simD("bin", 90), simD("boot", 40), simD("dev", 0), simD("etc", 2), simD("home", 60), simD("lib", 90), simD("media", 90), simD("mnt", 90), simD("opt", 30), simD("proc", 0),
		simD("root", 1), simD("run", 0), simD("sbin", 90), simD("srv", 12), simD("sys", 0), simD("tmp", 0), simD("usr", 90), simD("var", 1)},
	"/etc": {simD("apt", 14), simD("cron.d", 40), simD("docker", 30), simD("fail2ban", 20), simD("logrotate.d", 40), simD("nginx", 2), simD("ssh", 20), simD("systemd", 40), simD("ufw", 40),
		simF("fstab", 742, 60), simF("hostname", 8, 60), simF("hosts", 221, 60), simF("issue", 27, 60), simF("os-release", 267, 60), simF("passwd", 1893, 30), simF("resolv.conf", 74, 1), simF("sudoers", 1714, 60)},
	"/etc/nginx":                 {simD("conf.d", 2), simD("sites-available", 2), simD("sites-enabled", 2), simD("snippets", 40), simF("fastcgi_params", 1007, 40), simF("mime.types", 5349, 40), simF("nginx.conf", 1482, 2), simF("proxy_params", 389, 40)},
	"/etc/nginx/sites-available": {simF("api.example.lan", 1264, 2), simF("default", 2412, 40), simF("static.example.lan", 836, 9)},
	"/etc/nginx/sites-enabled":   {simE("api.example.lan", "link", 41, "0755", "root", 2*24*time.Hour), simE("static.example.lan", "link", 44, "0755", "root", 9*24*time.Hour)},
	"/srv":                       {simD("www", 12)},
	"/srv/www":                   {simD("api", 3), simD("static", 12), simF("index.html", 612, 12)},
	"/home":                      {simD("deploy", 3)},
	"/root":                      {simD(".ssh", 20), simF(".bash_history", 6412, 0), simF(".bashrc", 3526, 60), simF("deploy.sh", 1180, 5), simF("notes.txt", 540, 8)},
	"/var":                       {simD("backups", 1), simD("cache", 2), simD("lib", 1), simD("log", 0), simD("www", 12)},
	"/var/log": {simD("nginx", 0), simD("postgresql", 1), simF("auth.log", 184220, 0), simF("dpkg.log", 96310, 3), simF("kern.log", 51200, 0), simF("syslog", 2410560, 0), simF("ufw.log", 31822, 0),
		simE("btmp", "file", 4224, "0600", "root", 24*time.Hour)},
	"/var/log/nginx": {simF("access.log", 8840220, 0), simF("error.log", 41210, 0), simF("access.log.1", 12804410, 1)},
	"/opt":           {simD("app", 12), simD("containerd", 30)},
	"/tmp":           {simD("systemd-private-1", 1), simF("deploy.lock", 5, 0)},
}

var simFiles = map[string]string{
	"/etc/hostname":   "web-01\n",
	"/etc/os-release": "PRETTY_NAME=\"Debian GNU/Linux 12 (bookworm)\"\nNAME=\"Debian GNU/Linux\"\nVERSION_ID=\"12\"\nVERSION=\"12 (bookworm)\"\nVERSION_CODENAME=bookworm\nID=debian\nHOME_URL=\"https://www.debian.org/\"\n",
	"/etc/hosts":      "127.0.0.1\tlocalhost\n127.0.1.1\tweb-01.example.lan web-01\n10.0.1.14\tdb-primary\n10.0.1.15\tdb-replica\n\n::1\tlocalhost ip6-localhost ip6-loopback\n",
	"/etc/nginx/nginx.conf": `user www-data;
worker_processes auto;
pid /run/nginx.pid;
include /etc/nginx/modules-enabled/*.conf;

events {
    worker_connections 1024;
}

http {
    sendfile on;
    tcp_nopush on;
    keepalive_timeout 65;
    server_tokens off;

    include /etc/nginx/mime.types;
    default_type application/octet-stream;

    # logs
    access_log /var/log/nginx/access.log;
    error_log /var/log/nginx/error.log warn;

    gzip on;
    gzip_types text/plain text/css application/json application/javascript;

    include /etc/nginx/conf.d/*.conf;
    include /etc/nginx/sites-enabled/*;
}
`,
	"/etc/nginx/sites-available/api.example.lan": `upstream api {
    server 127.0.0.1:3000;
    keepalive 16;
}

server {
    listen 80;
    server_name api.example.lan;

    location / {
        proxy_pass http://api;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_read_timeout 60s;
    }

    location /health {
        access_log off;
        return 200 "ok\n";
    }
}
`,
	"/root/deploy.sh": "#!/bin/sh\nset -eu\ncd /srv/www/api\ngit pull --ff-only\nnpm ci --omit=dev\nsystemctl restart api\n",
	"/root/notes.txt": "backup window: 02:00-03:00\nrenew certificates before the 15th\n",
}

func simDir(p string) string {
	p = "/" + strings.Trim(p, "/")
	if p == "/" || p == "" {
		return "/"
	}
	return p
}

func simFilesList(_ context.Context, raw json.RawMessage, _ bool) (any, error) {
	var p struct{ Path string }
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("invalid request")
	}
	dir := simDir(p.Path)
	ents, ok := simTree[dir]
	if !ok {
		ents = []FileEntry{}
	}
	out := append([]FileEntry(nil), ents...)
	sort.Slice(out, func(i, j int) bool {
		if (out[i].Type == "dir") != (out[j].Type == "dir") {
			return out[i].Type == "dir"
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return map[string]any{"path": dir, "entries": out}, nil
}

func simFilesRead(_ context.Context, raw json.RawMessage, _ bool) (any, error) {
	var p struct{ Path string }
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, errors.New("invalid request")
	}
	path := simDir(p.Path)
	c, ok := simFiles[path]
	if !ok {
		c = "# " + path + "\n"
	}
	return map[string]any{"path": path, "content": c, "size": len(c), "mtime": simNow.Add(-48 * time.Hour).UnixMilli(), "mode": "0644"}, nil
}

func simFilesStat(_ context.Context, raw json.RawMessage, _ bool) (any, error) {
	var p struct{ Path string }
	_ = json.Unmarshal(raw, &p)
	path := simDir(p.Path)
	st := FileStat{Name: path[strings.LastIndex(path, "/")+1:], Path: path, Type: "file", Size: 1024, Mode: "0644", Owner: "root", Group: "root",
		BTime: simNow.Add(-90 * 24 * time.Hour).Unix(), MTime: simNow.Add(-48 * time.Hour).Unix(), ATime: simNow.Add(-time.Hour).Unix()}
	if _, ok := simTree[path]; ok {
		st.Type, st.Size, st.Mode = "dir", 4096, "0755"
	}
	return st, nil
}

// simTerminal is a shell that answers a few commands with the text of a Debian host.
func simTerminal(ctx context.Context, _ json.RawMessage, sio *StreamIO) error {
	const prompt = "\x1b[01;32mroot@web-01\x1b[00m:\x1b[01;34m~\x1b[00m# "
	pr := func(s string) { _ = sio.Out([]byte(strings.ReplaceAll(s, "\n", "\r\n"))) }
	pr("Linux web-01 6.1.0-18-amd64 #1 SMP PREEMPT_DYNAMIC Debian 6.1.76-1 (2024-02-01) x86_64\n\nLast login: Mon Nov 30 18:04:12 2026 from 10.0.1.5\n" + prompt)
	var line []byte
	run := func(cmd string) {
		switch strings.TrimSpace(cmd) {
		case "":
		case "clear":
			pr("\x1b[2J\x1b[H")
		case "uptime":
			pr(" 13:41:07 up 40 days,  0:12,  2 users,  load average: 1.44, 1.20, 1.03\n")
		case "hostname":
			pr("web-01\n")
		case "whoami":
			pr("root\n")
		case "ls":
			pr("deploy.sh  notes.txt\n")
		case "free -h":
			pr("               total        used        free      shared  buff/cache   available\nMem:           7.8Gi       3.9Gi       1.1Gi       112Mi       2.8Gi       3.9Gi\nSwap:             0B          0B          0B\n")
		case "df -h":
			pr("Filesystem      Size  Used Avail Use% Mounted on\n/dev/sda1       100G   41G   54G  44% /\n/dev/sdb1       500G  120G  355G  25% /data\ntmpfs           3.9G     0  3.9G   0% /dev/shm\n")
		case "systemctl status nginx", "systemctl status nginx --no-pager":
			pr("\x1b[01;32m●\x1b[0m nginx.service - A high performance web server and a reverse proxy server\n     Loaded: loaded (/lib/systemd/system/nginx.service; enabled; preset: enabled)\n     Active: \x1b[01;32mactive (running)\x1b[0m since Sun 2026-10-25 13:29:31 UTC; 1 month 6 days ago\n   Main PID: 1204 (nginx)\n      Tasks: 5 (limit: 9407)\n     Memory: 12.4M\n        CPU: 4min 22.114s\n     CGroup: /system.slice/nginx.service\n             ├─1204 \"nginx: master process /usr/sbin/nginx -g daemon on; master_process on;\"\n             └─1205 \"nginx: worker process\"\n")
		case "docker ps":
			pr("CONTAINER ID   IMAGE            COMMAND                  CREATED       STATUS       PORTS                    NAMES\n3f2a91c0b7d1   nginx:1.25       \"/docker-entrypoint.…\"   5 weeks ago   Up 5 weeks   0.0.0.0:8080->80/tcp     shop\n9ac41e77d3b8   redis:7          \"docker-entrypoint.s…\"   5 weeks ago   Up 5 weeks   6379/tcp                 cache\n")
		default:
			pr("bash: " + strings.Fields(cmd)[0] + ": command not found\n")
		}
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-sio.Resize:
		case b, ok := <-sio.In:
			if !ok {
				return nil
			}
			for _, c := range b {
				switch {
				case c == '\r' || c == '\n':
					pr("\n")
					run(string(line))
					line = line[:0]
					pr(prompt)
				case c == 0x7f || c == 8:
					if len(line) > 0 {
						line = line[:len(line)-1]
						_ = sio.Out([]byte("\b \b"))
					}
				case c == 3:
					line = line[:0]
					pr("^C\n" + prompt)
				case c == 12:
					pr("\x1b[2J\x1b[H" + prompt + string(line))
				case c >= 0x20 && c < 0x7f:
					line = append(line, c)
					_ = sio.Out([]byte{c})
				}
			}
		}
	}
}
