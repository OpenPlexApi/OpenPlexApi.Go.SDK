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
func TestPMSAndHostedClientsUseSeparateDestinationsAndTokens(t *testing.T) {
	requests := make(chan *http.Request, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.Clone(context.Background())
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":7,"title":"Fixture","authToken":"","email":"fixture@example.invalid","friendlyName":"Fixture","hasPassword":false,"joinedAt":0,"twoFactorEnabled":false,"username":"fixture","uuid":"fixture-uuid"}`))
	}))
	defer server.Close()

	configuration := openplexapi.NewConfiguration()
	configuration.Servers = openplexapi.ServerConfigurations{{URL: server.URL}}
	configuration.OperationServers["PlexTvUsersAPIService.GetAccountJSON"] = openplexapi.ServerConfigurations{{URL: server.URL}}
	client := openplexapi.NewAPIClient(configuration)

	pmsContext := context.WithValue(context.Background(), openplexapi.ContextAPIKeys, map[string]openplexapi.APIKey{"token": {Key: "pms-secret"}})
	_, response, err := client.LibraryAPI.GetLibrarySectionsFallback(pmsContext).Execute()
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	pmsRequest := <-requests
	if pmsRequest.URL.Path != "/library/sections/" || pmsRequest.Header.Get("X-Plex-Token") != "pms-secret" {
		t.Fatalf("unexpected PMS request: %s %s token=%q", pmsRequest.Method, pmsRequest.URL, pmsRequest.Header.Get("X-Plex-Token"))
	}
	if got := pmsRequest.Header.Get("Accept"); got != "application/json" {
		t.Fatalf("unexpected PMS Accept: %q", got)
	}

	hostedContext := context.WithValue(context.Background(), openplexapi.ContextAPIKeys, map[string]openplexapi.APIKey{"token": {Key: "hosted-secret"}})
	_, response, err = client.PlexTvUsersAPI.GetAccountJSON(hostedContext).XPlexClientIdentifier("hosted-device").Execute()
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	hostedRequest := <-requests
	if hostedRequest.URL.Path != "/users/account.json" || hostedRequest.Header.Get("X-Plex-Token") != "hosted-secret" {
		t.Fatalf("unexpected hosted request: %s %s token=%q", hostedRequest.Method, hostedRequest.URL, hostedRequest.Header.Get("X-Plex-Token"))
	}
	if pmsRequest.Header.Get("X-Plex-Token") == hostedRequest.Header.Get("X-Plex-Token") {
		t.Fatal("PMS and hosted requests shared credentials")
	}
}

func TestNumericStringUnionPreservesWireVariant(t *testing.T) {
	var stream openplexapi.Stream
	if err := json.Unmarshal([]byte(`{"codec":"srt","displayTitle":"English","key":"/part/1","streamType":3,"id":1,"albumGain":-7.25,"albumPeak":"0.95","gain":"-3.5","minLines":2,"userID":"17"}`), &stream); err != nil {
		t.Fatal(err)
	}
	if got := stream.GetAlbumGain(); got.Float32 == nil || *got.Float32 != float32(-7.25) || got.String != nil {
		t.Fatalf("numeric variant not preserved: %#v", got)
	}
	if got := stream.GetAlbumPeak(); got.String == nil || *got.String != "0.95" || got.Float32 != nil {
		t.Fatalf("numeric string variant not preserved: %#v", got)
	}
	if got := stream.GetGain(); got.String == nil || *got.String != "-3.5" || got.Float32 != nil {
		t.Fatalf("gain string variant not preserved: %#v", got)
	}
	if got := stream.GetMinLines(); got.Int32 == nil || *got.Int32 != 2 || got.String != nil {
		t.Fatalf("minLines numeric variant not preserved: %#v", got)
	}
	if got := stream.GetUserID(); got.String == nil || *got.String != "17" || got.Int32 != nil {
		t.Fatalf("userID string variant not preserved: %#v", got)
	}
	encoded, err := json.Marshal(stream)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(encoded, &wire); err != nil {
		t.Fatal(err)
	}
	if _, ok := wire["albumGain"].(float64); !ok {
		t.Fatalf("albumGain wire number coerced: %s", encoded)
	}
	if _, ok := wire["albumPeak"].(string); !ok {
		t.Fatalf("albumPeak wire string coerced: %s", encoded)
	}
}
