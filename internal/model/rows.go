package model

import (
	"fmt"

	"github.com/agent-substrate/substrate/pkg/proto/ateapipb"
)

type ActorKey struct {
	Atespace string
	Name     string
}

type ActorRow struct {
	Key        ActorKey
	Name       string
	Status     string
	Atespace   string
	WorkerPool string
	Error      string
}

type WorkerRow struct {
	WorkerPod     string
	WorkerPool    string
	AssignedActor string
	Status        string
}

func ActorRows(actors []*ateapipb.Actor, errorsByActor map[ActorKey]string) []ActorRow {
	rows := make([]ActorRow, 0, len(actors))
	for _, actor := range actors {
		if actor == nil {
			continue
		}
		meta := actor.GetMetadata()
		key := ActorKey{Atespace: meta.GetAtespace(), Name: meta.GetName()}
		rows = append(rows, ActorRow{
			Key:        key,
			Name:       key.Name,
			Status:     actor.GetStatus().String(),
			Atespace:   key.Atespace,
			WorkerPool: actor.GetWorkerPoolName(),
			Error:      errorsByActor[key],
		})
	}
	return rows
}

func WorkerRows(workers []*ateapipb.Worker) []WorkerRow {
	rows := make([]WorkerRow, 0, len(workers))
	for _, worker := range workers {
		if worker == nil {
			continue
		}
		assigned := actorLabel(worker.GetAssignment().GetActor())
		status := "FREE"
		if assigned != "" {
			status = "ASSIGNED"
		}
		rows = append(rows, WorkerRow{
			WorkerPod:     worker.GetWorkerPod(),
			WorkerPool:    worker.GetWorkerPool(),
			AssignedActor: assigned,
			Status:        status,
		})
	}
	return rows
}

func actorLabel(ref *ateapipb.ObjectRef) string {
	if ref == nil || ref.GetName() == "" {
		return ""
	}
	if ref.GetAtespace() == "" {
		return ref.GetName()
	}
	return fmt.Sprintf("%s/%s", ref.GetAtespace(), ref.GetName())
}
