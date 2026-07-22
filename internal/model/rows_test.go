package model

import (
	"testing"

	"github.com/agent-substrate/substrate/pkg/proto/ateapipb"
)

func TestActorRowsPreserveStatusAndActionErrors(t *testing.T) {
	rows := ActorRows([]*ateapipb.Actor{
		{
			Metadata:       &ateapipb.ResourceMetadata{Atespace: "ate-golden", Name: "hello4"},
			Status:         ateapipb.Actor_STATUS_SUSPENDED,
			WorkerPoolName: "primary-pool",
		},
	}, map[ActorKey]string{{Atespace: "ate-golden", Name: "hello4"}: "no worker available"})

	if len(rows) != 1 {
		t.Fatalf("len(rows) = %d", len(rows))
	}
	row := rows[0]
	if row.Name != "hello4" || row.Atespace != "ate-golden" || row.Status != "STATUS_SUSPENDED" || row.WorkerPool != "primary-pool" {
		t.Fatalf("unexpected row: %+v", row)
	}
	if row.Error != "no worker available" {
		t.Fatalf("Error = %q", row.Error)
	}
}

func TestWorkerRowsInferStatusFromAssignment(t *testing.T) {
	rows := WorkerRows([]*ateapipb.Worker{
		{
			WorkerPool: "primary-pool",
			WorkerPod:  "worker-0",
			Assignment: &ateapipb.Assignment{Actor: &ateapipb.ObjectRef{Atespace: "ate-golden", Name: "hello4"}},
		},
		{
			WorkerPool: "secondary-pool",
			WorkerPod:  "worker-1",
		},
	})

	if rows[0].AssignedActor != "ate-golden/hello4" || rows[0].Status != "ASSIGNED" {
		t.Fatalf("unexpected assigned row: %+v", rows[0])
	}
	if rows[1].AssignedActor != "" || rows[1].Status != "FREE" {
		t.Fatalf("unexpected free row: %+v", rows[1])
	}
}
