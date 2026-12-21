package main

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/oscar-martin/rfactor2telegrambot/pkg/servers"
)

const defaultWebServerAddress = ":8080"

// config is the bot configuration, read from the environment.
type config struct {
	Token         string
	APIDomain     string
	LiveMapDomain string
	WebServerAddr string
	Servers       []serverConfig
}

type serverConfig struct {
	ID  string
	URL string
}

// loadConfig reads and checks the whole configuration and reports every
// problem at once, each with what the value should look like.
func loadConfig(getenv func(string) string) (config, error) {
	var problems []string
	add := func(format string, a ...any) { problems = append(problems, fmt.Sprintf(format, a...)) }

	cfg := config{
		Token:         strings.TrimSpace(getenv(EnvTelegramToken)),
		APIDomain:     strings.TrimRight(strings.TrimSpace(getenv(EnvHotlapsDomain)), "/"),
		LiveMapDomain: strings.TrimRight(strings.TrimSpace(getenv(EnvLiveMapDomain)), "/"),
		WebServerAddr: strings.TrimSpace(getenv(EnvWebServerAddress)),
	}

	switch {
	case cfg.Token == "":
		add("%s is not set: use the token @BotFather gave you (123456789:AA...)", EnvTelegramToken)
	case !validToken(cfg.Token):
		add("%s does not look like a bot token: it must be 123456789:AA... as @BotFather gives it", EnvTelegramToken)
	}

	checkBaseURL := func(name, value, example string) {
		if value == "" {
			add("%s is not set: %s", name, example)
			return
		}
		if err := httpURL(value); err != nil {
			add("%s=%q %s: %s", name, value, err, example)
		}
	}
	checkBaseURL(EnvHotlapsDomain, cfg.APIDomain, "the hotlaps API, e.g. https://api.example.com")
	checkBaseURL(EnvLiveMapDomain, cfg.LiveMapDomain, "the public address of this bot's web server, used in the live map links, e.g. https://live.example.com")

	if cfg.WebServerAddr == "" {
		cfg.WebServerAddr = defaultWebServerAddress
	} else if _, port, err := net.SplitHostPort(cfg.WebServerAddr); err != nil || !validPort(port) {
		add("%s=%q is not an address to listen on: use :8080 or 0.0.0.0:8080", EnvWebServerAddress, cfg.WebServerAddr)
	}

	srvs, serverProblems := parseServers(getenv(EnvServers))
	cfg.Servers = srvs
	problems = append(problems, serverProblems...)

	if len(problems) > 0 {
		return cfg, errors.New("invalid configuration:\n  - " + strings.Join(problems, "\n  - "))
	}
	return cfg, nil
}

const serversFormat = `the format is "ID1,http://host:port;ID2,http://host:port"`

// parseServers reads RF2_SERVERS: entries "ID,URL" separated by ";".
func parseServers(value string) ([]serverConfig, []string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, []string{fmt.Sprintf("%s is not set: the rFactor 2 servers to follow, %s", EnvServers, serversFormat)}
	}
	var srvs []serverConfig
	var problems []string
	seen := map[string]bool{}
	for _, entry := range strings.Split(value, ";") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue // a trailing ";"
		}
		id, u, ok := strings.Cut(entry, ",")
		id, u = strings.TrimSpace(id), strings.TrimSpace(u)
		switch {
		case !ok || strings.Contains(u, ","):
			problems = append(problems, fmt.Sprintf("%s entry %q must be ID,URL: %s", EnvServers, entry, serversFormat))
			continue
		case id == "":
			problems = append(problems, fmt.Sprintf("%s entry %q has no ID: %s", EnvServers, entry, serversFormat))
			continue
		case seen[id]:
			problems = append(problems, fmt.Sprintf("%s has the ID %q twice: each server needs its own ID", EnvServers, id))
			continue
		}
		seen[id] = true
		check := u
		if !strings.Contains(check, "://") {
			check = "http://" + check
		}
		if err := httpURL(check); err != nil {
			problems = append(problems, fmt.Sprintf("%s entry %q: the URL %s: %s", EnvServers, entry, err, serversFormat))
			continue
		}
		srvs = append(srvs, serverConfig{ID: id, URL: strings.TrimRight(u, "/")})
	}
	if len(srvs) == 0 && len(problems) == 0 {
		problems = append(problems, fmt.Sprintf("%s has no servers: %s", EnvServers, serversFormat))
	}
	return srvs, problems
}

// httpURL checks a base URL: http or https and a host.
func httpURL(value string) error {
	u, err := url.Parse(value)
	if err != nil {
		return errors.New("is not a URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("must start with http:// or https://")
	}
	if u.Host == "" || strings.HasPrefix(u.Host, ":") {
		return errors.New("has no host")
	}
	return nil
}

func validToken(token string) bool {
	id, secret, ok := strings.Cut(token, ":")
	if !ok || len(secret) < 20 {
		return false
	}
	_, err := strconv.ParseUint(id, 10, 64)
	return err == nil
}

func validPort(port string) bool {
	n, err := strconv.Atoi(port)
	return err == nil && n > 0 && n < 65536
}

func (cfg config) servers() []servers.Server {
	ss := make([]servers.Server, 0, len(cfg.Servers))
	for _, s := range cfg.Servers {
		ss = append(ss, servers.NewServer(s.ID, s.URL, cfg.LiveMapDomain))
	}
	return ss
}
