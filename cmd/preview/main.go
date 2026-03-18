package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"preview/internal/server"
)

type config struct {
	root string
	addr string
}

func main() {
	cfg, err := parseConfig(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("previewing %s on http://%s", cfg.root, cfg.addr)
	for _, u := range advertisedURLs(portOf(cfg.addr), localIPs()) {
		log.Printf("  %s", u)
	}
	if err := http.ListenAndServe(cfg.addr, server.New(cfg.root)); err != nil {
		log.Fatal(err)
	}
}

func parseConfig(args []string) (config, error) {
	fs := flag.NewFlagSet("preview", flag.ContinueOnError)
	addr := fs.String("addr", "0.0.0.0:8123", "listen address")
	if err := fs.Parse(args); err != nil {
		return config{}, err
	}

	root := "."
	if fs.NArg() > 1 {
		return config{}, fmt.Errorf("expected at most one root directory")
	}
	if fs.NArg() == 1 {
		root = fs.Arg(0)
	}

	absRoot, err := filepath.Abs(root)
	if err != nil {
		return config{}, err
	}

	return config{
		root: absRoot,
		addr: *addr,
	}, nil
}

func advertisedURLs(port string, ips []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(ips)+2)
	ordered := append([]string(nil), ips...)
	slices.Sort(ordered)

	add := func(u string) {
		if _, ok := seen[u]; ok {
			return
		}
		seen[u] = struct{}{}
		out = append(out, u)
	}

	add("http://127.0.0.1:" + port)
	add("http://localhost:" + port)

	for _, ip := range ordered {
		ip = strings.TrimSpace(ip)
		if ip == "" {
			continue
		}
		add("http://" + net.JoinHostPort(ip, port))
	}

	return out
}

func localIPs() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}

	ips := make([]string, 0, len(ifaces))
	seen := map[string]struct{}{}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ip := ipFromAddr(addr)
			if ip == "" || ip == "127.0.0.1" {
				continue
			}
			if _, ok := seen[ip]; ok {
				continue
			}
			seen[ip] = struct{}{}
			ips = append(ips, ip)
		}
	}
	slices.Sort(ips)
	return ips
}

func portOf(addr string) string {
	_, port, err := net.SplitHostPort(addr)
	if err != nil || port == "" {
		return "8123"
	}
	return port
}

func ipFromAddr(addr net.Addr) string {
	switch v := addr.(type) {
	case *net.IPNet:
		if ip := v.IP.To4(); ip != nil {
			return ip.String()
		}
	case *net.IPAddr:
		if ip := v.IP.To4(); ip != nil {
			return ip.String()
		}
	}
	return ""
}
