package main

import (
	"fmt"
	"net/url"

	"github.com/jackc/pgx/v5/pgxpool"
)

// localHosts are the only hosts the seed may talk to. host.docker.internal is this machine as
// seen from inside the container the seed runs in.
var localHosts = map[string]bool{
	"localhost":            true,
	"127.0.0.1":            true,
	"::1":                  true,
	"host.docker.internal": true,
}

// checkLocalDatabase rejects a database URL that could connect anywhere but this machine. It asks
// pgx which hosts it would really use, because a URL such as ...@localhost/db?host=example.com
// connects to example.com.
func checkLocalDatabase(databaseURL string) error {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return fmt.Errorf("invalid database URL")
	}
	hosts := []string{config.ConnConfig.Host}
	for _, fallback := range config.ConnConfig.Fallbacks {
		hosts = append(hosts, fallback.Host)
	}
	for _, host := range hosts {
		if !localHosts[host] {
			return fmt.Errorf("refusing to seed a non-local database (host %q)", host)
		}
	}
	return nil
}

// checkLocalAPI rejects an API URL that does not point at this machine
func checkLocalAPI(apiURL string) error {
	u, err := url.Parse(apiURL)
	if err != nil || u.Scheme != "http" || !localHosts[u.Hostname()] {
		return fmt.Errorf("refusing to seed against a non-local API (%q)", apiURL)
	}
	return nil
}
