//go:build integration

package api

import (
	"context"
	"os"
	"testing"
)

func TestIntegrationReadOnly(t *testing.T) {
	base, key := os.Getenv("ONEPANEL_TEST_BASE_URL"), os.Getenv("ONEPANEL_TEST_API_KEY")
	if base == "" || key == "" {
		t.Skip("integration credentials not set")
	}
	c := New(ClientConfig{BaseURL: base, APIKey: key})
	var out any
	if e := c.DoJSON(context.Background(), RequestOptions{Method: "GET", Path: "/api/v2/dashboard/base/os"}, &out); e != nil {
		t.Fatal(e)
	}
}
