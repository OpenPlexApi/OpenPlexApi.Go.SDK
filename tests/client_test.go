package openplexapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	openplexapi "github.com/OpenPlexApi/OpenPlexApi.Go.SDK"
)

func TestHostedAccountDestinationAndHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/account.json" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("X-Plex-Client-Identifier") != "fixture-device" {
			t.Errorf("unexpected client identifier: %q", r.Header.Get("X-Plex-Client-Identifier"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":7,"title":"fixture","authToken":"","email":"fixture@example.invalid","friendlyName":"Fixture","hasPassword":false,"joinedAt":0,"twoFactorEnabled":false,"username":"fixture","uuid":"fixture-uuid"}`))
	}))
	defer server.Close()
	configuration := openplexapi.NewConfiguration()
	configuration.OperationServers["PlexTvUsersAPIService.GetAccountJSON"] = openplexapi.ServerConfigurations{{URL: server.URL}}
	client := openplexapi.NewAPIClient(configuration)
	response, httpResponse, err := client.PlexTvUsersAPI.GetAccountJSON(context.Background()).XPlexClientIdentifier("fixture-device").Execute()
	if err != nil {
		t.Fatal(err)
	}
	defer httpResponse.Body.Close()
	if response == nil || response.GetId() != 7 {
		t.Fatalf("unexpected decoded account: %#v", response)
	}
	encoded, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(encoded, &wire); err != nil {
		t.Fatal(err)
	}
	if wire["id"] != float64(7) {
		t.Fatalf("unexpected JSON wire value: %s", encoded)
	}
}
