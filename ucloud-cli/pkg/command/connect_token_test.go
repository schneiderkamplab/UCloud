package command

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"ucloud.dk/ucloud_cli/pkg/shared"
)

func TestTokenLogin(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/refresh" || r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		fmt.Fprint(w, `{"accessToken":"header.eyJzdWIiOiJ0ZXN0In0.signature"}`)
	}))
	defer server.Close()
	cfg, err := shared.ReadConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Environments[cfg.DefaultEnvironment] = shared.Environment{URL: server.URL}
	if _, err = shared.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if err = (&ConnectCommand{Token: "test-token"}).Execute(); err != nil {
		t.Fatal(err)
	}
	if err = (&ConnectCommand{Token: "invalid"}).Execute(); err == nil {
		t.Fatal("accepted invalid token")
	}
	cfg, err = shared.ReadConfig()
	if err != nil || cfg.Username != "test" || cfg.TokenServer != server.URL || cfg.TokenRef != "test-token" {
		t.Fatal("validated session was not preserved")
	}
}
