package customerio_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/customerio/go-customerio/v3"
)

func TestListWorkspaces(t *testing.T) {
	response := `{"workspaces":[
		{"id":101,"name":"Production","messages_sent":1200,"billable_messages_sent":900,"people":450,"object_types":3,"objects":27},
		{"id":102,"name":"Staging","messages_sent":0,"billable_messages_sent":0,"people":12,"object_types":0,"objects":0}
	]}`
	api, srv := broadcastReadServer(t, http.StatusOK, response, func(req *http.Request) {
		expectBroadcastGet(t, req, "/v1/workspaces", nil)
	})
	defer srv.Close()

	workspaces, err := api.ListWorkspaces(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []customerio.Workspace{
		{ID: 101, Name: "Production", MessagesSent: 1200, BillableMessagesSent: 900, People: 450, ObjectTypes: 3, Objects: 27},
		{ID: 102, Name: "Staging", People: 12},
	}
	if !reflect.DeepEqual(workspaces, want) {
		t.Errorf("want %#v got %#v", want, workspaces)
	}
}

func TestListWorkspacesEmpty(t *testing.T) {
	for _, response := range []string{`{"workspaces":[]}`, `{"workspaces":null}`} {
		api, srv := broadcastReadServer(t, http.StatusOK, response, nil)

		workspaces, err := api.ListWorkspaces(context.Background())
		srv.Close()
		if err != nil {
			t.Fatalf("%s: %v", response, err)
		}
		if len(workspaces) != 0 {
			t.Errorf("%s: expected no workspaces, got %#v", response, workspaces)
		}
	}
}

func TestListWorkspacesError(t *testing.T) {
	api, srv := broadcastReadServer(t, http.StatusUnprocessableEntity, `{"errors":[{"detail":"usage unavailable","status":"422"}]}`, nil)
	defer srv.Close()

	workspaces, err := api.ListWorkspaces(context.Background())
	checkStatusError(t, err, http.StatusUnprocessableEntity)
	if workspaces != nil {
		t.Errorf("expected nil workspaces, got %#v", workspaces)
	}
}
