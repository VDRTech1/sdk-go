// Command vdr is the VDR Tech command line (https://vdrtech.ai/docs/api/).
//
//	vdr configure
//	vdr compute list-instances
//	vdr compute create-instance --name web-1 --type micro --ssh-key "$(cat ~/.ssh/id_ed25519.pub)" --wait
//	vdr resources tag-resource --id vm-3f9a2c7d1e04 --tags '{"env":"prod"}'
//
// The commands come from the API model (zz_ops.go is generated).
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	vdr "vdrtech.ai/sdk-go"
)

type param struct {
	Name, In, Kind, Doc string
	Req                 bool
}

type op struct {
	Name, Command, Method, Path, Summary string
	Async                                bool
	Params                               []param
}

type service struct {
	Name, Title string
	Ops         []op
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:]))
}

func usage() {
	fmt.Fprint(os.Stderr, "usage: vdr [--profile NAME] [--endpoint URL] <service> <command> [--param value …]\n       vdr configure [--profile NAME]\n       vdr version\n\nservices:\n")
	for _, s := range services {
		fmt.Fprintf(os.Stderr, "  %-12s %s\n", s.Name, s.Title)
	}
	fmt.Fprint(os.Stderr, "\nvdr <service> help   lists a service's commands\n")
}

func run(ctx context.Context, args []string) int {
	var opts []vdr.Option
	for len(args) > 0 && strings.HasPrefix(args[0], "--") {
		switch args[0] {
		case "--profile":
			if len(args) < 2 {
				usage()
				return 2
			}
			opts = append(opts, vdr.WithProfile(args[1]))
			os.Setenv("VDR_PROFILE", args[1])
			args = args[2:]
		case "--endpoint":
			if len(args) < 2 {
				usage()
				return 2
			}
			opts = append(opts, vdr.WithEndpoint(args[1]))
			args = args[2:]
		default:
			usage()
			return 2
		}
	}
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		usage()
		return 0
	}
	switch args[0] {
	case "version":
		fmt.Println("vdr " + vdr.Version)
		return 0
	case "configure":
		return configure()
	}
	var svc *service
	for i := range services {
		if services[i].Name == args[0] {
			svc = &services[i]
		}
	}
	if svc == nil {
		fmt.Fprintf(os.Stderr, "vdr: no service %q\n", args[0])
		usage()
		return 2
	}
	if len(args) < 2 || args[1] == "help" || args[1] == "--help" {
		fmt.Fprintf(os.Stderr, "%s — %s\n\ncommands:\n", svc.Name, svc.Title)
		for _, o := range svc.Ops {
			fmt.Fprintf(os.Stderr, "  %-24s %s\n", o.Command, o.Summary)
		}
		return 0
	}
	var o *op
	for i := range svc.Ops {
		if svc.Ops[i].Command == args[1] {
			o = &svc.Ops[i]
		}
	}
	if o == nil {
		fmt.Fprintf(os.Stderr, "vdr: no command %q in %s; see: vdr %s help\n", args[1], svc.Name, svc.Name)
		return 2
	}
	vals, wait, err := flags(o, args[2:])
	if errors.Is(err, errHelp) {
		help(svc, o)
		return 0
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "vdr:", err)
		return 2
	}
	c, err := vdr.New(opts...)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	path, query, body, err := build(o, vals)
	if err != nil {
		fmt.Fprintln(os.Stderr, "vdr:", err)
		return 2
	}
	var out json.RawMessage
	if err := c.Raw(ctx, o.Method, path, query, body, &out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if wait && svc.Name == "compute" {
		var x struct {
			ID string `json:"id"`
		}
		json.Unmarshal(out, &x)
		switch o.Name {
		case "CreateInstance", "StartInstance", "RebootInstance":
			fmt.Fprintln(os.Stderr, "waiting until "+x.ID+" is running …")
			if _, err := c.Compute.WaitInstance(ctx, x.ID, "running"); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
		case "StopInstance":
			if _, err := c.Compute.WaitInstance(ctx, x.ID, "stopped"); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
		case "DeleteInstance":
			if err := c.Compute.WaitInstanceDeleted(ctx, vals["id"]); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
		}
		if o.Name != "DeleteInstance" {
			c.Raw(ctx, "GET", "/v1/compute/instances/"+url.PathEscape(x.ID), nil, nil, &out)
		}
	}
	if len(out) > 0 {
		var v any
		if json.Unmarshal(out, &v) == nil {
			b, _ := json.MarshalIndent(v, "", "  ")
			fmt.Println(string(b))
		}
	}
	return 0
}

var errHelp = errors.New("help")

func help(svc *service, o *op) {
	fmt.Fprintf(os.Stderr, "vdr %s %s — %s\n\n", svc.Name, o.Command, o.Summary)
	for _, p := range o.Params {
		req := ""
		if p.Req {
			req = " (required)"
		}
		fmt.Fprintf(os.Stderr, "  --%-20s %s%s %s\n", flagName(p.Name), p.Kind, req, p.Doc)
	}
	if o.Async {
		fmt.Fprint(os.Stderr, "  --wait                 wait until the work is done\n")
	}
	fmt.Fprint(os.Stderr, "  --cli-input-json JSON  all the parameters as one JSON object\n")
}

func flagName(s string) string { return strings.ReplaceAll(s, "_", "-") }

// flags reads --name value pairs into the op's parameters.
func flags(o *op, args []string) (map[string]string, bool, error) {
	vals := map[string]string{}
	wait := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--help" || a == "-h" {
			return nil, false, errHelp
		}
		if a == "--wait" {
			wait = true
			continue
		}
		name, v, hasEq := strings.Cut(strings.TrimPrefix(a, "--"), "=")
		if !strings.HasPrefix(a, "--") {
			return nil, false, fmt.Errorf("unexpected %q", a)
		}
		if name == "cli-input-json" {
			if !hasEq {
				if i+1 >= len(args) {
					return nil, false, errors.New("--cli-input-json needs a value")
				}
				i++
				v = args[i]
			}
			var m map[string]any
			if err := json.Unmarshal([]byte(v), &m); err != nil {
				return nil, false, fmt.Errorf("--cli-input-json: %v", err)
			}
			for k, x := range m {
				if s, ok := x.(string); ok {
					vals[k] = s
				} else {
					b, _ := json.Marshal(x)
					vals[k] = string(b)
				}
			}
			continue
		}
		var p *param
		for j := range o.Params {
			if flagName(o.Params[j].Name) == name {
				p = &o.Params[j]
			}
		}
		if p == nil {
			return nil, false, fmt.Errorf("no parameter --%s; see --help", name)
		}
		if !hasEq {
			if p.Kind == "bool" && (i+1 >= len(args) || strings.HasPrefix(args[i+1], "--")) {
				v = "true"
			} else {
				if i+1 >= len(args) {
					return nil, false, fmt.Errorf("--%s needs a value", name)
				}
				i++
				v = args[i]
			}
		}
		vals[p.Name] = v
	}
	for _, p := range o.Params {
		if _, ok := vals[p.Name]; p.Req && !ok {
			return nil, false, fmt.Errorf("--%s is required; see --help", flagName(p.Name))
		}
	}
	return vals, wait, nil
}

func build(o *op, vals map[string]string) (string, url.Values, []byte, error) {
	path := o.Path
	q := url.Values{}
	body := map[string]any{}
	for _, p := range o.Params {
		v, ok := vals[p.Name]
		if !ok {
			continue
		}
		switch p.In {
		case "path":
			path = strings.ReplaceAll(path, "{"+p.Name+"}", url.PathEscape(v))
		case "query":
			q.Set(p.Name, v)
		default:
			switch p.Kind {
			case "int":
				n, err := strconv.ParseInt(v, 10, 64)
				if err != nil {
					return "", nil, nil, fmt.Errorf("--%s must be a whole number", flagName(p.Name))
				}
				body[p.Name] = n
			case "float":
				f, err := strconv.ParseFloat(v, 64)
				if err != nil {
					return "", nil, nil, fmt.Errorf("--%s must be a number", flagName(p.Name))
				}
				body[p.Name] = f
			case "bool":
				b, err := strconv.ParseBool(v)
				if err != nil {
					return "", nil, nil, fmt.Errorf("--%s must be true or false", flagName(p.Name))
				}
				body[p.Name] = b
			case "json":
				var x any
				if err := json.Unmarshal([]byte(v), &x); err != nil {
					return "", nil, nil, fmt.Errorf("--%s must be JSON: %v", flagName(p.Name), err)
				}
				body[p.Name] = x
			default:
				body[p.Name] = v
			}
		}
	}
	var b []byte
	if o.Method == "POST" || o.Method == "PUT" || o.Method == "PATCH" {
		b, _ = json.Marshal(body)
	}
	return path, q, b, nil
}

// configure writes a profile to ~/.vdr/credentials (mode 0600).
func configure() int {
	profile := os.Getenv("VDR_PROFILE")
	if profile == "" {
		profile = "default"
	}
	in := bufio.NewReader(os.Stdin)
	ask := func(q string) string {
		fmt.Fprint(os.Stderr, q)
		s, _ := in.ReadString('\n')
		return strings.TrimSpace(s)
	}
	id := ask("Access key ID: ")
	secret := ask("Secret access key: ")
	if id == "" || secret == "" {
		fmt.Fprintln(os.Stderr, "vdr: nothing written")
		return 1
	}
	file := vdr.CredentialsFile()
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	prof := map[string][]string{}
	var order []string
	if b, err := os.ReadFile(file); err == nil {
		cur := ""
		for _, l := range strings.Split(string(b), "\n") {
			t := strings.TrimSpace(l)
			if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
				cur = t[1 : len(t)-1]
				order = append(order, cur)
				continue
			}
			if cur != "" && t != "" {
				prof[cur] = append(prof[cur], t)
			}
		}
	}
	if _, ok := prof[profile]; !ok {
		order = append(order, profile)
	}
	prof[profile] = []string{"access_key_id = " + id, "secret_access_key = " + secret}
	sort.SliceStable(order, func(i, j int) bool { return order[i] == "default" && order[j] != "default" })
	var b strings.Builder
	for _, p := range order {
		b.WriteString("[" + p + "]\n" + strings.Join(prof[p], "\n") + "\n\n")
	}
	tmp := file + ".tmp" + strconv.FormatInt(time.Now().UnixNano(), 36)
	if err := os.WriteFile(tmp, []byte(b.String()), 0o600); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := os.Rename(tmp, file); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Fprintf(os.Stderr, "Saved profile %q in %s\n", profile, file)
	return 0
}
