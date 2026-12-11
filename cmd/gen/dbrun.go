package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// dbrunFile is the file that the program writes with -dbmeta.
const dbrunFile = "src/data/generated/dbrun.json"

// products maps each driver to the products of dbrun that it can use. A
// driver that is not here has no server that dbrun starts. The names of the
// products are checked against the list of dbrun, so a wrong name stops the
// command.
var products = map[string][]string{
	"couchbase":     {"couchbase"},
	"surrealdb":     {"surrealdb"},
	"neo4j":         {"neo4j"},
	"influxdb":      {"influxdb"},
	"arangodb":      {"arangodb"},
	"databend":      {"databend"},
	"pinot":         {"pinot"},
	"rqlite":        {"rqlite"},
	"libsql":        {"libsql"},
	"avatica":       {"avatica", "phoenix"},
	"druid":         {"druid"},
	"trino":         {"trino", "presto"},
	"clickhouse":    {"clickhouse"},
	"drill":         {"drill"},
	"solr":          {"solr"},
	"elasticsearch": {"elasticsearch"},
	"opensearch":    {"opensearch"},
	"dynamodb":      {"dynamodb"},
	"bigquery":      {"bigquery"},
	"cosmos":        {"cosmos"},
	"spanner":       {"spanneremulator", "spanner"},
	"exasol":        {"exasol"},
	"hive":          {"hive", "impala"},
	"oracle":        {"oracle"},
	"cassandra":     {"cassandra", "scylla"},
	"odbc":          {"postgres", "mariadb", "mysql", "sqlserver", "sqlite3", "duckdb"},
}

// Dbrun is the content of dbrun.json.
type Dbrun struct {
	// Dbmeta is the version of the checkout of dbmeta that listed the releases.
	Dbmeta string `json:"dbmeta"`
	// Drivers are the entries of the drivers, by name.
	Drivers map[string]DbrunDriver `json:"drivers"`
}

// DbrunDriver says what dbrun starts for one driver.
type DbrunDriver struct {
	// Env is the variable that the program of the driver reads.
	Env string `json:"env"`
	// Products are the products of dbrun that the driver can use.
	Products []DbrunProduct `json:"products"`
}

// DbrunProduct is a product of dbrun, with its newest release.
type DbrunProduct struct {
	Product string `json:"product"`
	// Release is the newest release, which the selector of the product names.
	Release string `json:"release"`
	Kind    string `json:"kind"`
	// Tier is the tier of the release: verified, tested, nightly or staged.
	Tier string `json:"tier"`
	// Scheme is the scheme of the URL that dbrun prints for the release.
	Scheme string `json:"scheme"`
	// Releases are every release of the product.
	Releases []string `json:"releases"`
}

// entry is the part of an entry of dbrun list --json that the command uses.
type entry struct {
	Name    string `json:"name"`
	Product string `json:"product"`
	Kind    string `json:"kind"`
	Tier    string `json:"tier"`
	URL     string `json:"url"`
}

// runDbrun lists the releases of dbrun in the checkout of dbmeta in dir, and
// writes dbrun.json. It starts nothing: dbrun list and dbrun dsn only print.
func runDbrun(ctx context.Context, dir string) error {
	test := filepath.Join(dir, "test")
	bin, err := os.MkdirTemp("", "dbimp-site-dbrun-")
	if err != nil {
		return fmt.Errorf("making a directory for dbrun: %w", err)
	}
	defer os.RemoveAll(bin)
	exe := filepath.Join(bin, "dbrun")
	build := exec.CommandContext(ctx, "go", "build", "-o", exe, "./cmd/dbrun")
	build.Dir = test
	build.Env = append(os.Environ(), "GOWORK=off")
	if out, err := build.CombinedOutput(); err != nil {
		return fmt.Errorf("building dbrun in %s: %w: %s", test, err, out)
	}
	runList := func(args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, exe, args...)
		cmd.Dir = test
		cmd.Env = append(os.Environ(), "DBMETA_OWNER_NAME=dbimp")
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("running dbrun %s: %w", strings.Join(args, " "), err)
		}
		return out, nil
	}
	out, err := runList("list", "all", "--json")
	if err != nil {
		return err
	}
	var all []entry
	if err := json.Unmarshal(out, &all); err != nil {
		return fmt.Errorf("reading dbrun list: %w", err)
	}
	byProduct := map[string][]entry{}
	for _, e := range all {
		byProduct[e.Product] = append(byProduct[e.Product], e)
	}
	desc := exec.CommandContext(ctx, "git", "describe", "--tags")
	desc.Dir = dir
	tag, err := desc.Output()
	if err != nil {
		return fmt.Errorf("reading the version of dbmeta: %w", err)
	}
	res := Dbrun{Dbmeta: strings.TrimSpace(string(tag)), Drivers: map[string]DbrunDriver{}}
	names := make([]string, 0, len(products))
	for name := range products {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		dd := DbrunDriver{Env: strings.ToUpper(name) + "_DSN"}
		for _, p := range products[name] {
			list := byProduct[p]
			if len(list) == 0 {
				return fmt.Errorf("dbrun has no product %s, which the driver %s uses", p, name)
			}
			sel, err := runList("list", p)
			if err != nil {
				return err
			}
			// The first line is "product -> release".
			_, rel, ok := strings.Cut(strings.SplitN(string(sel), "\n", 2)[0], " -> ")
			if !ok {
				rel = list[len(list)-1].Name
			}
			rel = strings.TrimSpace(rel)
			dp := DbrunProduct{Product: p, Release: rel}
			for _, e := range list {
				dp.Releases = append(dp.Releases, e.Name)
				if e.Name == rel {
					dp.Kind, dp.Tier = e.Kind, e.Tier
				}
			}
			dsn, err := runList("dsn", "--json", rel)
			if err != nil {
				return err
			}
			var ents []entry
			if err := json.Unmarshal(dsn, &ents); err != nil || len(ents) == 0 {
				return fmt.Errorf("reading dbrun dsn %s: %v", rel, err)
			}
			if u, err := url.Parse(ents[0].URL); err == nil {
				dp.Scheme = u.Scheme
			}
			dd.Products = append(dd.Products, dp)
		}
		res.Drivers[name] = dd
	}
	buf, err := encode(res)
	if err != nil {
		return err
	}
	return write(dbrunFile, buf)
}
