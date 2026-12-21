package main

import (
	"strings"
	"testing"
)

const testToken = "123456789:AAtesttokenfortheconfigtests00"

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func validEnv() map[string]string {
	return map[string]string{
		EnvTelegramToken: testToken,
		EnvHotlapsDomain: "https://api.example.com/",
		EnvLiveMapDomain: "https://live.example.com",
		EnvServers:       "Server1,http://192.168.1.65:5397; Server2 , https://live2.example.com/ ;",
	}
}

func TestLoadConfig(t *testing.T) {
	cfg, err := loadConfig(env(validEnv()))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIDomain != "https://api.example.com" {
		t.Errorf("API domain %q: the trailing slash must go", cfg.APIDomain)
	}
	if cfg.WebServerAddr != defaultWebServerAddress {
		t.Errorf("web server address %q, want the default", cfg.WebServerAddr)
	}
	want := []serverConfig{{"Server1", "http://192.168.1.65:5397"}, {"Server2", "https://live2.example.com"}}
	if len(cfg.Servers) != len(want) {
		t.Fatalf("servers %+v, want %+v", cfg.Servers, want)
	}
	for i := range want {
		if cfg.Servers[i] != want[i] {
			t.Errorf("server %d = %+v, want %+v", i, cfg.Servers[i], want[i])
		}
	}
	ss := cfg.servers()
	if len(ss) != 2 || ss[1].ID != "Server2" || ss[1].LiveMapDomain != "https://live.example.com" {
		t.Errorf("servers built wrong: %+v", ss)
	}
}

func TestLoadConfigReportsEveryProblem(t *testing.T) {
	_, err := loadConfig(env(map[string]string{
		EnvTelegramToken:    "not-a-token",
		EnvLiveMapDomain:    "live.example.com",
		EnvServers:          "Server1,http://a:5397;Server1,http://b:5397;Server3;,http://c:1;Server5,ftp://d",
		EnvWebServerAddress: "8080",
	}))
	if err == nil {
		t.Fatal("a broken configuration was accepted")
	}
	for _, want := range []string{
		"TELEGRAM_TOKEN does not look like a bot token",
		"API_DOMAIN is not set",
		`LIVEMAP_DOMAIN="live.example.com" must start with http:// or https://`,
		`WEBSERVER_ADDRESS="8080" is not an address`,
		`the ID "Server1" twice`,
		`entry "Server3" must be ID,URL`,
		`entry ",http://c:1" has no ID`,
		`entry "Server5,ftp://d"`,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not say %q:\n%s", want, err)
		}
	}
}

func TestServersWithoutScheme(t *testing.T) {
	e := validEnv()
	e[EnvServers] = "Local,localhost:5397"
	cfg, err := loadConfig(env(e))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Servers[0].URL != "localhost:5397" {
		t.Errorf("url %q", cfg.Servers[0].URL)
	}
}

func TestMissingServers(t *testing.T) {
	for _, v := range []string{"", " ; ; "} {
		e := validEnv()
		e[EnvServers] = v
		if _, err := loadConfig(env(e)); err == nil || !strings.Contains(err.Error(), "RF2_SERVERS") {
			t.Errorf("RF2_SERVERS=%q: error %v", v, err)
		}
	}
}
